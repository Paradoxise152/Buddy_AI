package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientAgentRouter(Router *gin.RouterGroup) {
	// 依赖注入
	agentRepo := repo.NewAgentRepo(global.DB)
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	voiceRepo := repo.NewAiTtsVoiceRepo(global.DB)
	agentService := manage.NewClientAgentService(agentRepo, clientRepo, voiceRepo)
	agentHandler := v1.NewClientAgentHandler(agentService)

	ManageGroup := Router.Group("manage")
	{
		agentGroup := ManageGroup.Group("agent")
		agentGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			agentGroup.GET("list", agentHandler.List)
			agentGroup.POST("create", agentHandler.Create)
			agentGroup.PUT("update/:id", agentHandler.Update)
			agentGroup.DELETE("delete/:id", agentHandler.Delete)
		}
	}
}
