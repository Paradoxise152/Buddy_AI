package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

// InitAdminClientRouter 初始化 Client 路由
func InitAdminClientRouter(Router *gin.RouterGroup) {
	// 依赖注入
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	benefitRepo := repo.NewBenefitRepo(global.DB)
	brandRepo := repo.NewBrandRepo(global.DB)
	clientService := manage.NewClientManageService(clientRepo, benefitRepo, brandRepo)
	clientHandler := v1.NewAdminClientHandler(clientService)

	AdminGroup := Router.Group("admin")
	{
		clientGroup := AdminGroup.Group("client")
		clientGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
		clientGroup.POST("create", clientHandler.Create)
		clientGroup.PUT("update/:id", clientHandler.Update)
		clientGroup.DELETE("delete/:id", clientHandler.Delete)
		clientGroup.GET("list", clientHandler.List)
		clientGroup.GET("detail/:id", clientHandler.Detail)
		clientGroup.POST("enable/:id", clientHandler.Enable)
		clientGroup.POST("disable/:id", clientHandler.Disable)
		clientGroup.GET("search", clientHandler.Search)
	}
}
