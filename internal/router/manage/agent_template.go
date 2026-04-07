package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

// InitClientAgentTemplateRouter 初始化 Client Agent Template 路由
func InitClientAgentTemplateRouter(Router *gin.RouterGroup) {
	templateRepo := repo.NewAgentTemplateRepo(global.DB)
	templateService := manage.NewAgentTemplateService(templateRepo)
	templateHandler := v1.NewAgentTemplateHandler(templateService)

	ManageGroup := Router.Group("manage")
	{
		templateGroup := ManageGroup.Group("agent-template")
		templateGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			templateGroup.GET("detail/:id", templateHandler.Detail)
			templateGroup.GET("list", templateHandler.List)
		}
	}
}
