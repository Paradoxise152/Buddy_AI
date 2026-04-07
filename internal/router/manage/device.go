package manage

import (
	v1 "ASP/internal/api/v1/client"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientDeviceRouter(Router *gin.RouterGroup) {
	deviceRepo := repo.NewDeviceRepo(global.DB)
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	agentRepo := repo.NewAgentRepo(global.DB)
	deviceModelRepo := repo.NewDeviceModelRepo(global.DB)
	deviceService := manage.NewClientDeviceService(deviceRepo, clientRepo, agentRepo, deviceModelRepo)
	deviceHandler := v1.NewClientDeviceHandler(deviceService)

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		deviceGroup := clientGroup.Group("device")
		deviceGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			deviceGroup.GET("list", deviceHandler.List)
			deviceGroup.POST("create", deviceHandler.Create)
			deviceGroup.PUT("update/:id", deviceHandler.Update)
			deviceGroup.PUT("enable/:id", deviceHandler.Enable)
			deviceGroup.PUT("disable/:id", deviceHandler.Disable)
			deviceGroup.POST("set-agent", deviceHandler.SetAgent)
		}
	}
}
