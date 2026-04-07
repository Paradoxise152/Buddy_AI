package common

import (
	v1 "ASP/internal/api/v1/common"
	"ASP/internal/middleware"

	"github.com/gin-gonic/gin"
)

func InitUploadRouter(Router *gin.RouterGroup) {
	uploadHandler := v1.NewUploadHandler()
	CommonGroup := Router.Group("common")
	CommonGroup.Use(middleware.JWTAuth())
	{
		CommonGroup.POST("upload", uploadHandler.UploadFile)
	}
}
