package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	DoctorAppPort      string `mapstructure:"DOCTOR_APP_PORT"`
	DBConnectionString string `mapstructure:"DB_CONNECTION_STRING"`
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()
	viper.SetConfigFile(".env")

	_ = viper.BindEnv("DOCTOR_APP_PORT")
	_ = viper.BindEnv("DB_CONNECTION_STRING")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
