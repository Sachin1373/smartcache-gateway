package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int
	}

	Backend struct {
		URL string
	}

	Redis struct {
		Host string
		Port int
	}
}

func LoadConfig() *Config {

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("../configs")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("cannot read config")
	}

	var cfg Config
	err = viper.Unmarshal(&cfg)

	if err != nil {
		log.Fatal("cannot parse config")
	}

	return &cfg
}
