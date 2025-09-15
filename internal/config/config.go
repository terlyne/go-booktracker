package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

type ServerConfig struct {
	Address     string        `mapstructure:"address"`
	Timeout     time.Duration `mapstructure:"timeout"`
	IdleTimeout time.Duration `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"db_name"`
	SSLMode  string `mapstructure:"ssl_mode"`
}

type LoggingConfig struct {
	Level    string `mapstructure:"level"`
	FilePath string `mapstructure:"file_path"`
}

func New(configPath string) (*Config, error) {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config does not exist: %s", configPath)
	}
	var config Config

	configDirectory := filepath.Dir(configPath)
	configFileName := filepath.Base(configPath)
	configFileExt := strings.TrimPrefix(filepath.Ext(configFileName), ".")

	viper.SetConfigName(configFileName)
	viper.SetConfigType(configFileExt)
	viper.AddConfigPath(configDirectory)

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to download config file from %s: %w", configDirectory, err)
	}

	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshall config file: %w", err)
	}

	return &config, nil
}
