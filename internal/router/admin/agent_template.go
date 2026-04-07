package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/admin"

	"github.com/gin-gonic/gin"
)

// InitAdminAgentTemplateRouter 初始化 Agent Template 路由
func InitAdminAgentTemplateRouter(Router *gin.RouterGroup) {
	templateRepo := repo.NewAgentTemplateRepo(global.DB)
	templateService := admin.NewAgentTemplateService(templateRepo)
	templateHandler := v1.NewAgentTemplateHandler(templateService)

	AdminGroup := Router.Group("admin")
	{
		templateGroup := AdminGroup.Group("agent-template")
		templateGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))

		templateGroup.POST("create", templateHandler.Create)
		templateGroup.PUT("update/:id", templateHandler.Update)
		templateGroup.DELETE("delete/:id", templateHandler.Delete)
		templateGroup.GET("detail/:id", templateHandler.Detail)
		templateGroup.GET("list", templateHandler.List)
	}
}
