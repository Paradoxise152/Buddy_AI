package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitAdminDeviceModelRouter(Router *gin.RouterGroup) {
	deviceModelRepo := repo.NewDeviceModelRepo(global.DB)
	deviceModelService := manage.NewDeviceModelService(deviceModelRepo)
	deviceModelHandler := v1.NewAdminDeviceModelHandler(deviceModelService)

	AdminGroup := Router.Group("admin")
	{
		deviceModelGroup := AdminGroup.Group("device-model")
		deviceModelGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
		deviceModelGroup.POST("create", deviceModelHandler.Create)
		deviceModelGroup.DELETE("delete/:id", deviceModelHandler.Delete)
		deviceModelGroup.PUT("update/:id", deviceModelHandler.Update)
		deviceModelGroup.GET("list", deviceModelHandler.List)
		deviceModelGroup.GET("list-by-brand", deviceModelHandler.ListByBrand)
		deviceModelGroup.GET("list-by-client", deviceModelHandler.ListByClient)
		deviceModelGroup.GET("detail/:id", deviceModelHandler.Detail)
	}
}
