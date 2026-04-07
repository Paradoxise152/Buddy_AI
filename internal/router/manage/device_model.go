package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientDeviceModelRouter(Router *gin.RouterGroup) {
	db := global.DB
	deviceModelRepo := repo.NewDeviceModelRepo(db)
	brandRepo := repo.NewBrandRepo(db)
	deviceRepo := repo.NewDeviceRepo(db)
	agentRepo := repo.NewAgentRepo(db)

	srv := manage.NewClientDeviceModelService(deviceModelRepo, brandRepo, deviceRepo, agentRepo)
	handler := v1.NewClientDeviceModelHandler(srv)

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		group := clientGroup.Group("device-model")
		group.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			group.POST("create", handler.Create)
			group.PUT("update/:id", handler.Update)
			group.DELETE("delete/:id", handler.Delete)
			group.GET("list", handler.Search)
			group.GET("brand/:brand_id", handler.ListByBrand)
			group.GET("detail/:id", handler.Get)
		}
	}
}
