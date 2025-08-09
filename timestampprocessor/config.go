package timestampprocessor

import(
	"errors"
	"os"
	"regexp"
	"go.opentelemetry.io/collector/component"
	"gopkg.in/yaml.v3"
)

const (
	defaultsourcetype = "sourcetype"
)

type Config struct{
	SourcetypeAttribute string `mapstructure:"sourcetype_attribute"`
	SourcetypesConfigPath string `mapstructure:"sourcetypes_config_path"`
}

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

func (cfg *Config) Validate() error{
	if cfg.SourcetypesConfigPath == ""{
		return errors.New("sourcetypes config path must be specified")
	}

	if _, err := os.Stat(cfg.SourcetypesConfigPath); os.IsNotExist(err){
		return errors.New("sourcetypes config path not found" + cfg.SourcetypesConfigPath)
	}

	return nil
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

func createDefaultConfig() component.Config{
	return &Config{
		SourcetypeAttribute: defaultsourcetype,
	}
}