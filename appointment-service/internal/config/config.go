package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	AppointmentAppPort string `mapstructure:"APPOINTMENT_APP_PORT"`
	DBConnectionString string `mapstructure:"DB_CONNECTION_STRING"`
	DoctorServiceURL   string `mapstructure:"DOCTOR_SERVICE_URL"`
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()
	viper.SetConfigFile(".env")

	_ = viper.BindEnv("APPOINTMENT_APP_PORT")
	_ = viper.BindEnv("DB_CONNECTION_STRING")
	_ = viper.BindEnv("DOCTOR_SERVICE_URL")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
