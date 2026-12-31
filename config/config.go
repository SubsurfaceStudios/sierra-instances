package config

import (
	"github.com/spf13/viper"
)

func GetConfig() *viper.Viper {
	config := viper.New()
	config.SetConfigName("instances")

	// TODO load from file, probably /etc/sierra/instances.conf

	config.SetEnvPrefix("instances")
	config.AutomaticEnv()

	return config
}
