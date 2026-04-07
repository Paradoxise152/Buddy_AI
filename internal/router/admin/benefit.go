package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

// InitAdminBenefitRouter 初始化 Benefit 路由
func InitAdminBenefitRouter(Router *gin.RouterGroup) {
	benefitRepo := repo.NewBenefitRepo(global.DB)
	deviceModelRepo := repo.NewDeviceModelRepo(global.DB)
	rechargeRecordRepo := repo.NewRechargeRecordRepo(global.DB)
	benefitService := manage.NewBenefitService(benefitRepo, deviceModelRepo, rechargeRecordRepo)
	benefitHandler := v1.NewAdminBenefitHandler(benefitService)

	AdminGroup := Router.Group("admin")
	{
		benefitGroup := AdminGroup.Group("")
		benefitGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))

		benefitGroup.POST("client-benefit/create", benefitHandler.CreateClientBenefit)
		benefitGroup.GET("client-benefit/detail/:id", benefitHandler.ClientBenefitDetail)
		benefitGroup.GET("client-benefit/list", benefitHandler.ClientBenefitList)
		benefitGroup.PUT("client-benefit/update/:id", benefitHandler.UpdateClientBenefit)
		benefitGroup.DELETE("client-benefit/delete/:id", benefitHandler.DeleteClientBenefit)

		benefitGroup.POST("user-benefit/create", benefitHandler.CreateUserBenefit)
		benefitGroup.GET("user-benefit/detail/:id", benefitHandler.UserBenefitDetail)
		benefitGroup.GET("user-benefit/list", benefitHandler.UserBenefitList)
		benefitGroup.PUT("user-benefit/update/:id", benefitHandler.UpdateUserBenefit)
		benefitGroup.DELETE("user-benefit/delete/:id", benefitHandler.DeleteUserBenefit)

		benefitGroup.GET("benefit/device-model/validity/:id", benefitHandler.CheckDeviceModelValidity)
		benefitGroup.POST("benefit/device-model/recharge", benefitHandler.RechargeDeviceModel)
		benefitGroup.GET("benefit/device-model/recharge-records", benefitHandler.ListRechargeRecords)
	}
}
