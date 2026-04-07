package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/redis"

	"go.uber.org/zap"
)

func Redis() {
	rdb, err := redis.InitRedis(global.Config.Redis)
	if err != nil {
		global.Log.Fatal("Failed to connect to redis", zap.Error(err))
	}

	global.Redis = rdb
	global.Log.Info("Redis initialized successfully")
}
