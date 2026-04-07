package manage

import (
	v1 "ASP/internal/api/v1/common"
	"ASP/internal/middleware"

	"github.com/gin-gonic/gin"
)

func InitClientLLMRouter(Router *gin.RouterGroup) {
	// Reusing common handler as logic is identical
	llmHandler := v1.NewLLMHandler()

	ManageGroup := Router.Group("manage")
	{
		clientGroup := ManageGroup.Group("client")
		// Auth + Role + Rate Limit Middleware
		clientGroup.Use(middleware.JWTAuth(), middleware.RequireRole(middleware.RoleClient), middleware.LLMLimitMiddleware())
		{
			clientGroup.POST("llm/chat", llmHandler.ClientChatCompletion)
			clientGroup.POST("llm/stream", llmHandler.ClientChatCompletionStream)
		}
	}
}
