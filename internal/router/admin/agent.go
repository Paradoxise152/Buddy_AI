package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/xiaozhi"

	"github.com/gin-gonic/gin"
)

// InitAdminAgentRouter 初始化 Agent 路由
func InitAdminAgentRouter(Router *gin.RouterGroup) {
	agentRepo := repo.NewAgentRepo(global.DB)
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	voiceRepo := repo.NewAiTtsVoiceRepo(global.DB)
	agentService := xiaozhi.NewAgentManageService(agentRepo, clientRepo, voiceRepo)
	agentHandler := v1.NewAdminAgentHandler(agentService)

	AdminGroup := Router.Group("admin")
	{
		agentGroup := AdminGroup.Group("agent")
		agentGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))

		agentGroup.POST("create", agentHandler.Create)
		agentGroup.GET("detail/:id", agentHandler.Detail)
		agentGroup.GET("list", agentHandler.List)
		agentGroup.GET("list/client/:client_id", agentHandler.ListByClient)
		agentGroup.GET("search", agentHandler.Search)
		agentGroup.PUT("update/:id", agentHandler.Update)
		agentGroup.DELETE("delete/:id", agentHandler.Delete)

		agentGroup.GET("audit/list", agentHandler.ListAudit)
		agentGroup.POST("audit/:id/approve", agentHandler.Approve)
		agentGroup.POST("audit/:id/reject", agentHandler.Reject)
	}
}
