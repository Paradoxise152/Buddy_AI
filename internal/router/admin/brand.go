package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitAdminBrandRouter(Router *gin.RouterGroup) {
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	benefitRepo := repo.NewBenefitRepo(global.DB)
	brandRepo := repo.NewBrandRepo(global.DB)
	clientService := manage.NewClientManageService(clientRepo, benefitRepo, brandRepo)
	brandHandler := v1.NewAdminBrandHandler(clientService)

	AdminGroup := Router.Group("admin")
	{
		brandGroup := AdminGroup.Group("brand")
		brandGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
		brandGroup.POST("create", brandHandler.Create)
		brandGroup.GET("list", brandHandler.List)
		brandGroup.GET("list-by-client", brandHandler.ListByClient)
		brandGroup.GET("detail/:id", brandHandler.Detail)
		brandGroup.PUT("update/:id", brandHandler.Update)
		brandGroup.DELETE("delete/:id", brandHandler.Delete)
		brandGroup.GET("search", brandHandler.Search)
	}
}
