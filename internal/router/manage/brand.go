package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientBrandRouter(Router *gin.RouterGroup) {
	brandRepo := repo.NewBrandRepo(global.DB)
	brandService := manage.NewClientBrandService(brandRepo)
	brandHandler := v1.NewClientBrandHandler(brandService)

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		brandGroup := clientGroup.Group("brand")
		brandGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			brandGroup.POST("", brandHandler.Create)
			brandGroup.DELETE(":id", brandHandler.Delete)
			brandGroup.PUT(":id", brandHandler.Update)
			brandGroup.GET("", brandHandler.List)
			brandGroup.GET(":id", brandHandler.Get)
			brandGroup.GET("search", brandHandler.Query)
		}
	}
}
