package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/logger"
)

func Logger() {
	if err := logger.InitLogger(global.Config.Logger); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	global.Log = logger.Log
	global.Log.Info("Config loaded successfully")
}
