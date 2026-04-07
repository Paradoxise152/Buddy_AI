package initialize

import (
	"ASP/internal/config"
	"ASP/internal/global"

	"github.com/spf13/viper"
)

func Config() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}
	global.Config = cfg
	global.Viper = viper.GetViper()
}
