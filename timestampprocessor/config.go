package timestampprocessor

import(
	"errors"
	"os"
	"go.opentelemetry.io/collector/component"
)

const (
	defaultsourcetype = "sourcetype"
)

type Config struct{
	SourcetypeAttribute string `mapstructure:"sourcetype_attribute"`
	SourcetypesConfigPath string `mapstructure:"sourcetypes_config_path"`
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

func createDefaultConfig() component.Config{
	return &Config{
		SourcetypeAttribute: defaultsourcetype,
	}
}