package initialize

import (
	"ASP/internal/global"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/pkg/db"

	"go.uber.org/zap"
)

func Gorm() {
	database, err := db.InitDB(global.Config.Database)
	if err != nil {
		global.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	global.DB = database

	// Auto Migration
	global.Log.Info("Starting database migration...")
	if err := global.DB.AutoMigrate(
		&manage.AdminUser{},
		&manage.ClientBenefit{},
		&manage.RechargeRecord{},
		&manage.Client{},
		&manage.Brand{},
		&manage.DeviceModel{},
		&manage.User{},
		&manage.UserQuota{},
		&manage.UserBenefit{},
		&manage.UserDevice{},
		&manage.UsageLog{},
		&manage.AgentExtra{},
		&manage.DeviceExtra{},
		&manage.ModelExtra{},
		&manage.AgentTemplateExtra{},
		&manage.TtsVoiceExtra{},
		&xiaozhi.AiAgent{},
		&xiaozhi.AiAgentTemplate{},
		&xiaozhi.AiAgentContextProvider{},
		&xiaozhi.AiAgentPluginMapping{},
		&xiaozhi.AiAgentChatAudio{},
		&xiaozhi.AiAgentChatHistory{},
		&xiaozhi.AiAgentVoicePrint{},
		&xiaozhi.AiVoiceClone{},
		&xiaozhi.AiVoiceprint{},
		&xiaozhi.AiTtsVoice{},
		&xiaozhi.AiDevice{},
		&xiaozhi.AiOta{},
		&xiaozhi.AiModelConfig{},
		&xiaozhi.AiModelProvider{},
		&xiaozhi.AiRagDataset{},
		&xiaozhi.SysDictData{},
		&xiaozhi.SysDictType{},
		&xiaozhi.SysParams{},
		&xiaozhi.SysUser{},
		&xiaozhi.SysUserToken{},
	); err != nil {
		global.Log.Fatal("Failed to migrate database", zap.Error(err))
	}
	global.Log.Info("Database migration completed successfully")

	global.Log.Info("Starting tts voice extra sync...")
	if err := SyncTtsVoiceExtra(); err != nil {
		global.Log.Fatal("Failed to sync tts voice extra", zap.Error(err))
	}
	global.Log.Info("Tts voice extra sync completed successfully")
}
