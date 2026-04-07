package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientVoiceRouter(Router *gin.RouterGroup) {
	voiceRepo := repo.NewAiTtsVoiceRepo(global.DB)
	voiceService := manage.NewClientVoiceService(voiceRepo)
	voiceHandler := v1.NewClientVoiceHandler(voiceService)

	ManageGroup := Router.Group("manage")
	{
		voiceGroup := ManageGroup.Group("client/voice")
		voiceGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			voiceGroup.GET("list", voiceHandler.List)
			voiceGroup.GET("detail/:id", voiceHandler.Detail)
			voiceGroup.GET("search", voiceHandler.Search)
		}
	}
}
