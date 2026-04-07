package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientProfileRouter(Router *gin.RouterGroup) {
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	brandRepo := repo.NewBrandRepo(global.DB)
	deviceModelRepo := repo.NewDeviceModelRepo(global.DB)
	benefitRepo := repo.NewBenefitRepo(global.DB)

	profileService := manage.NewClientProfileService(clientRepo, brandRepo, deviceModelRepo, benefitRepo)
	profileHandler := v1.NewClientProfileHandler(profileService)

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		// Authenticated routes
		profileGroup := clientGroup.Group("")
		profileGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			profileGroup.GET("profile", profileHandler.GetProfile)
			profileGroup.PUT("profile", profileHandler.UpdateProfile)
			profileGroup.PUT("password", profileHandler.UpdatePassword)
		}
	}
}
