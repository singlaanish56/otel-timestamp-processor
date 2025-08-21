package timestampprocessor

import (

	"testing"

	"github.com/stretchr/testify/assert"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/component/componenttest"

)

func TestCreateDefaultConfiguration(t *testing.T) {
	factory := NewFactory()
	cfg := factory.CreateDefaultConfig()

	assert.NotNil(t, cfg, "failed to create default configuration")
	assert.NoError(t, componenttest.CheckConfigStruct(cfg))

	config, ok := cfg.(*Config)
	assert.True(t, ok, "failed to cast configuration to *Config")
	assert.Equal(t, defaultsourcetype, config.SourcetypeAttribute)
}

func TestType(t *testing.T) {
	factory := NewFactory()
	expectedType := component.MustNewType("timestampprocessor")
	assert.Equal(t, expectedType, factory.Type())
}
