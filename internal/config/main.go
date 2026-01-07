package config

import (
	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

type ConfigLogging struct {
	Level  string
	Format string
}

type Config struct {
	Logging ConfigLogging
}

func (c *Config) GetLoggingLevel() string {
	return c.Logging.Level
}

func (c *Config) GetLoggingFormat() string {
	return c.Logging.Format
}

func buildDefaultConfig() *Config {
	return &Config{
		Logging: ConfigLogging{
			Level:  "none",
			Format: "text",
		},
	}
}

func LoadConfig(fs afero.Fs, path string) (*Config, error) {
	contents, err := afero.ReadFile(fs, path)

	if err != nil {
		return &Config{}, err
	}

	cfg := buildDefaultConfig()
	err = yaml.Unmarshal(contents, cfg)

	return cfg, err
}
