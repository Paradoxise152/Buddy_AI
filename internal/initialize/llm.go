package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/llm"

	"go.uber.org/zap"
)

func LLM() {
	cfg := global.Config.LLM
	if cfg.APIKey == "" {
		global.Log.Warn("LLM configuration is missing API Key, skipping initialization")
		return
	}
	global.LLM = llm.NewClient(cfg.Endpoint, cfg.APIKey, cfg.Deployment, cfg.APIVersion)
	global.Log.Info("LLM initialized", zap.String("endpoint", cfg.Endpoint), zap.String("deployment", cfg.Deployment))
}
