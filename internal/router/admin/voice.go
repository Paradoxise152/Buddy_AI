package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/xiaozhi"

	"github.com/gin-gonic/gin"
)

func InitVoiceRouter(Router *gin.RouterGroup) {
	voiceRepo := repo.NewAiTtsVoiceRepo(global.DB)
	modelConfigRepo := repo.NewAiModelConfigRepo(global.DB)
	voiceService := xiaozhi.NewVoiceService(voiceRepo, modelConfigRepo)
	voiceHandler := v1.NewVoiceHandler(voiceService)

	manageGroup := Router.Group("manage")
	{
		voiceGroup := manageGroup.Group("voice")
		voiceGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))

		voiceGroup.POST("create", voiceHandler.Create)
		voiceGroup.GET("detail/:id", voiceHandler.Get)
		voiceGroup.GET("list", voiceHandler.List)
		voiceGroup.PUT("update/:id", voiceHandler.Update)
		voiceGroup.POST("enable/:id", voiceHandler.Enable)
		voiceGroup.POST("disable/:id", voiceHandler.Disable)
		voiceGroup.DELETE("delete/:id", voiceHandler.Delete)
	}
}
