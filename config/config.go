package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Port      string
	JWTSecret string
	DBUri     string
}

func LoadConfig(path string) (Config, error) {
	var config Config

	// Set the path and file type
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	// Read the config file
	if err := viper.ReadInConfig(); err != nil {
		return config, fmt.Errorf("error reading config file: %w", err)
	}

	// Unmarshal into struct
	err := viper.Unmarshal(&config)
	fmt.Println(config)
	if err != nil {
		return config, fmt.Errorf("unable to decode into struct: %w", err)
	}

	return config, nil
}
