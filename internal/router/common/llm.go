package common

import (
	v1 "ASP/internal/api/v1/common"
	"ASP/internal/middleware"

	"github.com/gin-gonic/gin"
)

func InitLLMRouter(Router *gin.RouterGroup) {
	llmHandler := v1.NewLLMHandler()
	CommonGroup := Router.Group("common")
	CommonGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleAdmin))
	{
		CommonGroup.POST("test/llm", llmHandler.ChatCompletion)
		CommonGroup.POST("test/llm/stream", llmHandler.ChatCompletionStream)
	}
}
