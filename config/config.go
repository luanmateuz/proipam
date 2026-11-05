package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const (
	configName = "proipam"
	envPrefix  = "PROIPAM"

	defaultDatabasePath = "./ipam.db"
	defaultDatabaseLog  = "development"
	defaultServerPort   = 8080
)

type LogLevel string

type Database struct {
	Path string   `mapstructure:"path"`
	Log  LogLevel `mapstructure:"log"`
}

type Server struct {
	Port int `mapstructure:"port"`
}

type Config struct {
	Database Database `mapstructure:"database"`
	Server   Server   `mapstructure:"server"`
}

func LoadConfig(path string) (*Config, error) {
	v := viper.New()

	v.SetDefault("database.path", defaultDatabasePath)
	v.SetDefault("database.log", defaultDatabaseLog)
	v.SetDefault("server.port", defaultServerPort)

	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	for _, key := range []string{"database.path", "database.log", "server.port"} {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("binding %s to the environment: %w", key, err)
		}
	}

	if path != "" {
		v.SetConfigFile(path)

		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("reading config file %s: %w", path, err)
		}
	} else {
		v.SetConfigName(configName)

		v.AddConfigPath(".")

		if err := v.ReadInConfig(); err != nil {
			var configFileNotFoundError viper.ConfigFileNotFoundError
			if !errors.As(err, &configFileNotFoundError) {
				return nil, fmt.Errorf("reading config file: %w", err)
			}
		}
	}

	var cfg Config

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshalling config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.Database.Path) == "" {
		return errors.New("database.path must not be empty")
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port is %d, must be between 1 and 65535", c.Server.Port)
	}

	return nil
}
