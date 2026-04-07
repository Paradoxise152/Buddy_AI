package manage

import (
	v1 "ASP/internal/api/v1/manage"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/repo"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

func InitClientAuthRouter(Router *gin.RouterGroup) {
	// 依赖注入
	clientRepo := repo.NewClientRepo(global.DB, global.DB)
	authService := manage.NewClientAuthService(clientRepo)
	authHandler := v1.NewClientAuthHandler(authService)

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		clientGroup.POST("login", authHandler.Login)

		// 需要认证的路由
		authGroup := clientGroup.Group("")
		authGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient))
		{
			authGroup.POST("logout", authHandler.Logout)
		}
	}
}
