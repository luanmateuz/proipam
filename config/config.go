package config

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/viper"
)

var (
	validLogLevels  = []string{"debug", "info", "warn", "error"}
	validLogFormats = []string{"json", "text"}
)

type Database struct {
	Path string `mapstructure:"path"`
}

type Log struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

type Server struct {
	Port int `mapstructure:"port"`
}

type Discovery struct {
	Enabled      bool          `mapstructure:"enabled"`
	Timeout      time.Duration `mapstructure:"timeout"`
	BatchSize    int           `mapstructure:"batch_size"`
	MaxAddresses int           `mapstructure:"max_addresses"`
	Privileged   bool          `mapstructure:"privileged"`
}

type Auth struct {
	Enabled    bool          `mapstructure:"enabled"`
	Username   string        `mapstructure:"username"`
	Password   string        `mapstructure:"password"`
	SessionTTL time.Duration `mapstructure:"session_ttl:"`
}

type Config struct {
	Database  Database  `mapstructure:"database"`
	Log       Log       `mapstructure:"log"`
	Auth      Auth      `mapstructure:"auth"`
	Server    Server    `mapstructure:"server"`
	Discovery Discovery `mapstructure:"discovery"`
}

const (
	configName = "proipam"
	envPrefix  = "PROIPAM"

	defaultDatabasePath = "./ipam.db"

	defaultLogLevel  = "info"
	defaultLogFormat = "text"
	defaultLogOutput = "stdout"

	defaultAuthEnabled    = true
	defaultAuthUsername   = "admin"
	defaultAuthPassword   = "proipam"
	defaultAuthSessionTTL = 12 * time.Hour
	minAuthSessionTTL     = time.Minute
	maxAuthPasswordBytes  = 72

	defaultServerPort = 8080

	defaultDiscoveryEnabled      = false
	defaultDiscoveryTimeout      = 2 * time.Second
	defaultDiscoveryBatchSize    = 256
	defaultDiscoveryMaxAddresses = 1024
	maxDiscoveryBatchSize        = 65535
	maxDiscoveryAddresses        = 65535
	minDiscoveryTimeout          = 10 * time.Millisecond
)

func LoadConfig(path string) (*Config, error) {
	v := viper.New()

	v.SetDefault("database.path", defaultDatabasePath)
	v.SetDefault("log.level", defaultLogLevel)
	v.SetDefault("log.format", defaultLogFormat)
	v.SetDefault("log.output", defaultLogOutput)
	v.SetDefault("auth.enabled", defaultAuthEnabled)
	v.SetDefault("auth.username", defaultAuthUsername)
	v.SetDefault("auth.password", defaultAuthPassword)
	v.SetDefault("auth.session_ttl", defaultAuthSessionTTL)
	v.SetDefault("server.port", defaultServerPort)
	v.SetDefault("discovery.enabled", defaultDiscoveryEnabled)
	v.SetDefault("discovery.timeout", defaultDiscoveryTimeout)
	v.SetDefault("discovery.batch_size", defaultDiscoveryBatchSize)
	v.SetDefault("discovery.max_addresses", defaultDiscoveryMaxAddresses)
	v.SetDefault("discovery.privileged", false)

	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	for _, key := range []string{
		"database.path",
		"log.level",
		"log.format",
		"log.output",
		"auth.enabled",
		"auth.username",
		"auth.password",
		"auth.session_ttl",
		"server.port",
		"discovery.enabled",
		"discovery.timeout",
		"discovery.batch_size",
		"discovery.max_addresses",
		"discovery.privileged",
	} {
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
			if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); !ok {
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

	if !slices.Contains(validLogLevels, c.Log.Level) {
		return fmt.Errorf("log.level is %s, must be one of %s", c.Log.Level, strings.Join(validLogLevels, ", "))
	}

	if !slices.Contains(validLogFormats, c.Log.Format) {
		return fmt.Errorf("log.format is %s, must be one of %s", c.Log.Format, strings.Join(validLogFormats, ", "))
	}

	if strings.TrimSpace(c.Log.Output) == "" {
		return errors.New("log.output must be stdout, stderr or the path of log file")
	}

	if strings.TrimSpace(c.Auth.Username) == "" {
		return errors.New("auth.username must not be empty")
	}

	if c.Auth.Password == "" {
		return errors.New("auth.password must not be empty")
	}

	if len(c.Auth.Password) > maxAuthPasswordBytes {
		return fmt.Errorf("auth.password must not exceed %d bytes", maxAuthPasswordBytes)
	}

	if c.Auth.SessionTTL < minAuthSessionTTL {
		return fmt.Errorf("auth.session_ttl is %s, must be at least %s", c.Auth.SessionTTL, minAuthSessionTTL)
	}

	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port is %d, must be between 1 and 65535", c.Server.Port)
	}

	if c.Discovery.Timeout < minDiscoveryTimeout {
		return fmt.Errorf("discovery.timeout is %s, must be at least %s", c.Discovery.Timeout, minDiscoveryTimeout)
	}

	if c.Discovery.BatchSize < 1 || c.Discovery.BatchSize > maxDiscoveryBatchSize {
		return fmt.Errorf("discovery.batch_size is %d, must be between 1 and %d", c.Discovery.BatchSize, maxDiscoveryBatchSize)
	}

	if c.Discovery.MaxAddresses < 1 || c.Discovery.MaxAddresses > maxDiscoveryAddresses {
		return fmt.Errorf("discovery.max_addresses is %d, must be at least 1 and %d", c.Discovery.MaxAddresses, maxDiscoveryAddresses)
	}

	return nil
}
