package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	DBHost           string `mapstructure:"DB_HOST"`
	DBUser           string `mapstructure:"DB_USER"`
	DBPassword       string `mapstructure:"DB_PASSWORD"`
	DBManagementName string `mapstructure:"DB_MANAGEMENT_NAME"`
	DBTenantsName    string `mapstructure:"DB_TENANTS_NAME"`
	DBPort           string `mapstructure:"DB_PORT"`
	Port             string `mapstructure:"PORT"`
	JWTSecret        string `mapstructure:"JWT_SECRET"`
}

func LoadConfig() (*Config, error) {
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "password")
	viper.SetDefault("DB_MANAGEMENT_NAME", "accessra_management")
	viper.SetDefault("DB_TENANTS_NAME", "accessra_tenants")
	viper.SetDefault("JWT_SECRET", "accessra_secret_key")

	viper.AutomaticEnv()
	// Allow reading from .env file if present
	viper.SetConfigFile(".env")
	if err := viper.ReadInConfig(); err != nil {
		// It's okay if .env doesn't exist
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Println("No .env file found, using environment variables")
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
