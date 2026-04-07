package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitAdminDeviceRouter(Router *gin.RouterGroup) {
	deviceRepo := repo.NewDeviceRepo(global.DB)
	deviceModelRepo := repo.NewDeviceModelRepo(global.DB)
	deviceService := manage.NewDeviceManageService(deviceRepo, deviceModelRepo)
	handler := v1.NewAdminDeviceHandler(deviceService)

	AdminGroup := Router.Group("admin")
	{
		deviceGroup := AdminGroup.Group("device")
		deviceGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
		deviceGroup.POST("create", handler.Create)
		deviceGroup.PUT("update/:id", handler.Update)
		deviceGroup.PUT("enable/:id", handler.Enable)
		deviceGroup.PUT("disable/:id", handler.Disable)
		deviceGroup.PUT("activate/:id", handler.Activate)

		deviceGroup.PUT("enable/mac/:mac", handler.EnableByMac)
		deviceGroup.PUT("enable/sn/:sn", handler.EnableBySn)
		deviceGroup.PUT("disable/mac/:mac", handler.DisableByMac)
		deviceGroup.PUT("disable/sn/:sn", handler.DisableBySn)
		deviceGroup.PUT("activate/mac/:mac", handler.ActivateByMac)
		deviceGroup.PUT("activate/sn/:sn", handler.ActivateBySn)

		deviceGroup.GET("list", handler.List)
		deviceGroup.GET("mac/:mac", handler.GetByMac)
		deviceGroup.GET("sn/:sn", handler.GetBySn)
	}
}
