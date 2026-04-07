package admin

import (
	v1 "ASP/internal/api/v1/admin"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/admin"

	"github.com/gin-gonic/gin"
)

// InitAdminUserRouter 初始化 AdminUser 路由
func InitAdminUserRouter(Router *gin.RouterGroup) {
	// 依赖注入
	adminUserRepo := repo.NewAdminUserRepository(global.DB)
	adminUserService := admin.NewAdminUserService(adminUserRepo)
	adminUserHandler := v1.NewAdminUserHandler(adminUserService)

	AdminUserGroup := Router.Group("admin")
	{
		AdminUserGroup.POST("register", adminUserHandler.Register)
		AdminUserGroup.POST("login", adminUserHandler.Login)
		AdminUserGroup.POST("logout", adminUserHandler.Logout)

		profileGroup := AdminUserGroup.Group("")
		profileGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
		{
			profileGroup.PUT("profile", adminUserHandler.UpdateProfile)
			profileGroup.PUT("profile/password", adminUserHandler.UpdatePassword)
		}
	}
}
