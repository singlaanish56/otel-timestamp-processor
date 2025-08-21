package timestampprocessor

import (
	"context"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/consumer"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/processor"
	"go.uber.org/zap"
	"errors"
	"os"
	"regexp"
	"gopkg.in/yaml.v3"
)

type PatternConfig struct{
	Regex string `yaml:regex`
	Layout string `yaml:layout`
}

type SourcetypeConfig struct{
	Patterns []PatternConfig `yaml:"patterns"`
}

type compiledPattern struct{
	regex *regexp.Regexp
	layout string
}


type timestampProcessor struct {
	logger              *zap.Logger
	config              *Config
	compiledPatterns    map[string][]compiledPattern
	sourcetypeAttribute string
}

func newTimestampProcessor(set processor.Settings, cfg *Config) (*timestampProcessor, error) {
	return &timestampProcessor{
		logger:              set.Logger,
		config:              cfg,
		sourcetypeAttribute: cfg.SourcetypeAttribute,
	}, nil
}

func loadAndCompilePatterns(path string) (map[string][]compiledPattern, error){
	yamlfile, err := os.ReadFile(path)
	if err != nil{
		return nil, err
	}

	var sourcetypes map[string]SourcetypeConfig
	if err := yaml.Unmarshal(yamlfile, &sourcetypes); err != nil{
		return nil, err
	}

	compiled := make(map[string][]compiledPattern)
	for st,sc := range sourcetypes{
		if len(sc.Patterns) ==0{
			continue;
		}

		patterns := make([]compiledPattern, 0 , len(sc.Patterns))
		for _, p:= range sc.Patterns{
			re, err := regexp.Compile(p.Regex)
			if err != nil{
				  return nil, errors.New("invalid regex for the sourcetype" + st + ":" + err.Error())
			}

			if !hasCaptureTheTimeGroup(re, "time"){
				return nil, errors.New("regex for the sourcetype "+ st +": "+"didn't capture the time"+err.Error())
			}


			patterns = append(patterns, compiledPattern{regex: re, layout: p.Layout})
		}

		compiled[st] = patterns
	}

	return compiled, nil
}

func hasCaptureTheTimeGroup(re *regexp.Regexp, name string) bool{
	for _,n := range re.SubexpNames(){
		if n==name{
			return true
		}
	}

	return false
}

func (p *timestampProcessor) Start(ctx context.Context, host component.Host) error {
	p.logger.Info("Starting the timestamp processor")

	patterns, err := loadAndCompilePatterns(p.config.SourcetypesConfigPath)
	if err != nil {
		p.logger.Error("Failed to load and compile the sourcetypes yaml", zap.Error(err))
		return err
	}

	p.compiledPatterns = patterns
	p.logger.Info("Successfully loaded sourcetypes patterns", zap.Int("sourcetype_count", len(patterns)))

	return nil
}

func (p *timestampProcessor) Shutdown(ctx context.Context) error {
	p.logger.Info("Stopping the timestamp processor")
	return nil
}

func (p *timestampProcessor) Capabilities() consumer.Capabilities {
	return consumer.Capabilities{MutatesData: true}
}

func (p *timestampProcessor) processLogs(ctx context.Context, ld plog.Logs) (plog.Logs, error) {

	resourceLogs := ld.ResourceLogs()
	for i := range resourceLogs.Len() {
		scopeLogs := resourceLogs.At(i).ScopeLogs()
		for j := range scopeLogs.Len() {
			logRecords := scopeLogs.At(j).LogRecords()
			for k := range logRecords.Len() {
				p.parseTimestamp(logRecords.At(k))
			}
		}
	}

	return ld, nil
}

func (p *timestampProcessor) parseTimestamp(lr plog.LogRecord) {

	sourceTypeValue, ok := lr.Attributes().Get(p.sourcetypeAttribute)

	if !ok || sourceTypeValue.AsString() == "" {
		return
	}

	sourcetype := sourceTypeValue.AsString()

	patterns, ok := p.compiledPatterns[sourcetype]

	if !ok {
		return
	}

	logBody := lr.Body().AsString()
	if logBody == "" {
		return
	}

	for _, pattern := range patterns {

		matches := pattern.regex.FindStringSubmatch(logBody)
		if matches == nil {
			continue
		}

		timeStr := ""
		for i, name := range pattern.regex.SubexpNames() {
			if name == "time" && i < len(matches) {
				timeStr = matches[i]
				break
			}
		}

		if timeStr == "" {
			p.logger.Debug("Regex matched but time capture group not found or empty",
				zap.String("sourcetype", sourcetype),
				zap.String("regex", pattern.regex.String()))

			continue
		}

		t, err := time.Parse(pattern.layout, timeStr)

		if err != nil {
			p.logger.Debug("Failed to parse extraced timestamp",
				zap.String("sourcetype", sourcetype),
				zap.String("time_string", timeStr),
				zap.String("layout", pattern.layout),
				zap.Error(err))
			continue
		}

		lr.SetTimestamp(pcommon.NewTimestampFromTime(t))
		return
	}
}
