package timestampprocessor

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidConfig(t *testing.T) {

	tmpFile, err := os.CreateTemp("", "sourcetypes*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	tests := []struct {
		name        string
		cfg         *Config
		expectedErr string
	}{
		{
			name: "valid_config",
			cfg: &Config{
				SourcetypeAttribute:   "custom_sourcetype",
				SourcetypesConfigPath: tmpFile.Name(),
			},
			expectedErr: "",
		},
		{
			name: "missing_config_path",
			cfg: &Config{
				SourcetypeAttribute:   "custom_sourcetype",
				SourcetypesConfigPath: "",
			},
			expectedErr: "sourcetypes config path must be specified",
		},
		{
			name: "non_existent_config_path",
			cfg: &Config{
				SourcetypeAttribute:   "custom_sourcetype",
				SourcetypesConfigPath: "/path/does/not/exist.yaml",
			},
			expectedErr: "sourcetypes config path not found/path/does/not/exist.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.expectedErr != "" {
				assert.EqualError(t, err, tt.expectedErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestCreateDefaultConfig(t *testing.T) {
	cfg := createDefaultConfig().(*Config)
	assert.Equal(t, defaultsourcetype, cfg.SourcetypeAttribute)
	assert.Empty(t, cfg.SourcetypesConfigPath)
}
