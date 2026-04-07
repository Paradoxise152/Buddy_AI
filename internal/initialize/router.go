package initialize

import (
	_ "ASP/doc/swagger"
	"ASP/internal/global"
	"ASP/internal/middleware"
	"ASP/internal/router/admin"
	"ASP/internal/router/common"
	manageRouter "ASP/internal/router/manage"
	"strings"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Routers 初始化路由
func Routers() *gin.Engine {
	mode := strings.ToLower(global.Config.Server.Mode)
	switch mode {
	case "release":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	Router := gin.New()
	Router.Use(gin.Logger())
	Router.Use(middleware.Recovery())
	Router.Use(middleware.RateLimit())
	Router.Use(middleware.Cors())
	// 注册路由
	PublicGroup := Router.Group("")
	{
		// 健康检查
		PublicGroup.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
			})
		})

		// Swagger Documentation
		PublicGroup.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// 注册业务路由
	ApiV1Group := Router.Group("/api/v1")
	admin.InitAdminUserRouter(ApiV1Group)
	admin.InitAdminClientRouter(ApiV1Group)
	admin.InitAdminBrandRouter(ApiV1Group)
	admin.InitAdminBenefitRouter(ApiV1Group)
	admin.InitVoiceRouter(ApiV1Group)
	admin.InitAdminAgentRouter(ApiV1Group)
	admin.InitAdminAgentTemplateRouter(ApiV1Group)
	admin.InitAdminDeviceModelRouter(ApiV1Group)
	admin.InitAdminDeviceRouter(ApiV1Group)
	manageRouter.InitClientAuthRouter(ApiV1Group)
	manageRouter.InitClientProfileRouter(ApiV1Group)
	manageRouter.InitClientBrandRouter(ApiV1Group)
	manageRouter.InitClientDeviceModelRouter(ApiV1Group)
	manageRouter.InitClientVoiceRouter(ApiV1Group)
	manageRouter.InitClientAgentRouter(ApiV1Group)
	manageRouter.InitClientAgentTemplateRouter(ApiV1Group)
	manageRouter.InitClientDeviceRouter(ApiV1Group)
	manageRouter.InitClientLLMRouter(ApiV1Group)
	common.InitUploadRouter(ApiV1Group)
	common.InitLLMRouter(ApiV1Group)

	global.Router = Router
	return Router
}
