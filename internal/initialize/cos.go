package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/cos"

	"go.uber.org/zap"
)

func COS() {
	cfg := global.Config.COS
	if cfg.Bucket == "" || cfg.SecretID == "" {
		global.Log.Warn("COS configuration is missing, skipping initialization")
		return
	}
	global.COS = cos.NewClient(cfg.Region, cfg.Bucket, cfg.SecretID, cfg.SecretKey, cfg.Domain)
	global.Log.Info("COS initialized", zap.String("bucket", cfg.Bucket), zap.String("region", cfg.Region))
}
