package timestampprocessor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.opentelemetry.io/collector/processor"
	"go.uber.org/zap/zaptest"
)

func TestProcessorStart(t *testing.T) {
	testdataPath := "testdata/sourcetypes.yaml"

	tests := []struct {
		name        string
		config      *Config
		shouldError bool
	}{
		{
			name: "valid_config",
			config: &Config{
				SourcetypeAttribute:   "sourcetype",
				SourcetypesConfigPath: testdataPath,
			},
			shouldError: false,
		},
		{
			name: "invalid_config_path",
			config: &Config{
				SourcetypeAttribute:   "sourcetype",
				SourcetypesConfigPath: "nonexistent.yaml",
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := zaptest.NewLogger(t)
			settings := processor.Settings{
				TelemetrySettings: component.TelemetrySettings{
					Logger: logger,
				},
			}

			proc, err := newTimestampProcessor(settings, tt.config)
			require.NoError(t, err)

			err = proc.Start(context.Background(), nil)
			if tt.shouldError {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, proc.compiledPatterns)
			assert.Equal(t, 8, len(proc.compiledPatterns), "Expected 8 sourcetypes: apache, nginx, nginx.log, app.log, custom_json, syslog, custom_app, and mongodb")
		})
	}
}

func TestProcessLogsSuccess(t *testing.T) {
	testdataPath := "testdata/sourcetypes.yaml"

	cfg := &Config{
		SourcetypeAttribute:   "sourcetype",
		SourcetypesConfigPath: testdataPath,
	}

	logger := zaptest.NewLogger(t)
	settings := processor.Settings{
		TelemetrySettings: component.TelemetrySettings{
			Logger: logger,
		},
	}

	proc, err := newTimestampProcessor(settings, cfg)
	require.NoError(t, err)
	require.NoError(t, proc.Start(context.Background(), nil))

	tests := []struct {
		name         string
		sourcetype   string
		logBody      string
		expectedTime time.Time
		shouldModify bool
	}{
		{
			name:         "apache_common_log",
			sourcetype:   "apache",
			logBody:      "10.0.0.1 - - [25/Sep/2023:12:34:56] \"GET / HTTP/1.1\" 200 123",
			expectedTime: time.Date(2023, time.September, 25, 12, 34, 56, 0, time.UTC),
			shouldModify: true,
		},
		{
			name:         "nginx_access_log",
			sourcetype:   "nginx",
			logBody:      `192.168.1.1 - user [15/Aug/2023:10:45:30] "POST /api/v1/data HTTP/1.1" 201 1234`,
			expectedTime: time.Date(2023, time.August, 15, 10, 45, 30, 0, time.UTC),
			shouldModify: true,
		},
		{
			name:         "json_log_with_iso8601",
			sourcetype:   "custom_json",
			logBody:      `{"level":"info","msg":"Request processed","timestamp":"2023-07-20T08:15:30Z"}`,
			expectedTime: time.Date(2023, time.July, 20, 8, 15, 30, 0, time.UTC),
			shouldModify: true,
		},
		{
			name:         "syslog_format",
			sourcetype:   "syslog",
			logBody:      "Mar 15 12:30:45 2023 server systemd[1]: Starting System Logging Service...",
			expectedTime: time.Date(2023, time.March, 15, 12, 30, 45, 0, time.UTC),
			shouldModify: true,
		},
		{
			name:         "custom_app_log",
			sourcetype:   "custom_app",
			logBody:      "level=INFO timestamp=2023-09-10 15:20:35.123 message='User logged in' user_id=12345",
			expectedTime: time.Date(2023, time.September, 10, 15, 20, 35, 123000000, time.UTC),
			shouldModify: true,
		},
		{
			name:         "mongodb_log",
			sourcetype:   "mongodb",
			logBody:      `{"op":"query","ns":"db.collection","t":{"date":"2023-11-05T18:22:31.456"},"msg":"Slow query"}`,
			expectedTime: time.Date(2023, time.November, 5, 18, 22, 31, 456000000, time.UTC),
			shouldModify: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := plog.NewLogs()
			rl := logs.ResourceLogs().AppendEmpty()
			sl := rl.ScopeLogs().AppendEmpty()
			lr := sl.LogRecords().AppendEmpty()


			lr.Body().SetStr(tt.logBody)

			if tt.sourcetype != "" {
				lr.Attributes().PutStr(cfg.SourcetypeAttribute, tt.sourcetype)
			}

			result, err := proc.processLogs(context.Background(), logs)
			require.NoError(t, err)

			processedLr := result.ResourceLogs().At(0).ScopeLogs().At(0).LogRecords().At(0)

			if tt.shouldModify {
				assert.Equal(t, pcommon.NewTimestampFromTime(tt.expectedTime), processedLr.Timestamp())
			} else {
				assert.Equal(t, pcommon.Timestamp(0), processedLr.Timestamp())
			}
		})
	}
}

func TestCapabilities(t *testing.T) {
	proc, err := newTimestampProcessor(processor.Settings{}, &Config{})
	require.NoError(t, err)

	caps := proc.Capabilities()
	assert.True(t, caps.MutatesData)
}

func TestShutdown(t *testing.T) {
	logger := zaptest.NewLogger(t)
	settings := processor.Settings{
		TelemetrySettings: component.TelemetrySettings{
			Logger: logger,
		},
	}
	proc, err := newTimestampProcessor(settings, &Config{})
	require.NoError(t, err)

	err = proc.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestProcessLogsFailure(t *testing.T) {
	testdataPath := "testdata/sourcetypes.yaml"

	cfg := &Config{
		SourcetypeAttribute:   "sourcetype",
		SourcetypesConfigPath: testdataPath,
	}

	logger := zaptest.NewLogger(t)
	settings := processor.Settings{
		TelemetrySettings: component.TelemetrySettings{
			Logger: logger,
		},
	}

	proc, err := newTimestampProcessor(settings, cfg)
	require.NoError(t, err)
	require.NoError(t, proc.Start(context.Background(), nil))

	tests := []struct {
		name        string
		sourcetype  string
		logBody     string
		description string
	}{
		{
			name:        "missing_sourcetype",
			logBody:     "10.0.0.1 - - [25/Sep/2023:12:34:56] \"GET / HTTP/1.1\" 200 123",
			description: "Log record without sourcetype attribute should not be modified",
		},
		{
			name:        "empty_sourcetype",
			sourcetype:  "",
			logBody:     "10.0.0.1 - - [25/Sep/2023:12:34:56] \"GET / HTTP/1.1\" 200 123",
			description: "Log record with empty sourcetype should not be modified",
		},
		{
			name:        "unknown_sourcetype",
			sourcetype:  "unknown_type",
			logBody:     "10.0.0.1 - - [25/Sep/2023:12:34:56] \"GET / HTTP/1.1\" 200 123",
			description: "Log record with unknown sourcetype should not be modified",
		},
		{
			name:        "empty_body",
			sourcetype:  "apache",
			logBody:     "",
			description: "Empty log body should not be modified",
		},
		{
			name:        "no_timestamp_match",
			sourcetype:  "apache",
			logBody:     "Invalid log format without timestamp",
			description: "Log body without matching timestamp pattern should not be modified",
		},
		{
			name:        "invalid_timestamp_format",
			sourcetype:  "custom_json",
			logBody:     `{"level":"info","msg":"test","timestamp":"2023-13-45T99:99:99Z"}`,
			description: "Log with invalid timestamp format should not be modified",
		},
		{
			name:        "partial_timestamp_match",
			sourcetype:  "apache",
			logBody:     "10.0.0.1 - - [25/InvalidMonth/2023:12:34:56]",
			description: "Log with partially matching timestamp should not be modified",
		},
		{
			name:        "mismatched_format",
			sourcetype:  "custom_json",
			logBody:     `{"timestamp":"25/Sep/2023:12:34:56"}`,
			description: "Log with timestamp in wrong format for sourcetype should not be modified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := plog.NewLogs()
			rl := logs.ResourceLogs().AppendEmpty()
			sl := rl.ScopeLogs().AppendEmpty()
			lr := sl.LogRecords().AppendEmpty()

			lr.Body().SetStr(tt.logBody)

			if tt.sourcetype != "" {
				lr.Attributes().PutStr(cfg.SourcetypeAttribute, tt.sourcetype)
			}

			result, err := proc.processLogs(context.Background(), logs)
			require.NoError(t, err)

			processedLr := result.ResourceLogs().At(0).ScopeLogs().At(0).LogRecords().At(0)

			assert.Equal(t, pcommon.Timestamp(0), processedLr.Timestamp(), tt.description)
		})
	}
}
