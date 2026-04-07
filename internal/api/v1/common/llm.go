package common

import (
	common "ASP/internal/api/v1/DTO/common"
	"ASP/internal/global"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

type LLMHandler struct{}

func NewLLMHandler() *LLMHandler {
	return &LLMHandler{}
}

// ChatCompletion handles LLM chat completion (Non-streaming)
// @Summary      Chat Completion (Non-streaming)
// @Description  LLM chat completion with system and user prompts (Non-streaming)
// @Tags         Common
// @Accept       json
// @Produce      json
// @Param        request body common.TestLLMRequest true "System Prompt and User Prompt"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /common/test/llm [post]
func (h *LLMHandler) ChatCompletion(c *gin.Context) {
	var req common.TestLLMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client := global.LLM.GetClient()
	resp, err := client.CreateChatCompletion(
		c.Request.Context(),
		openai.ChatCompletionRequest{
			Model: openai.GPT3Dot5Turbo, // Default fallback
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: req.SystemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: req.Prompt,
				},
			},
		},
	)

	if err != nil {
		global.Log.Error("LLM Test Failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"response": resp.Choices[0].Message.Content})
}

// ChatCompletionStream handles LLM chat completion (Streaming)
// @Summary      Chat Completion (Streaming)
// @Description  LLM chat completion with system and user prompts (Streaming)
// @Tags         Common
// @Accept       json
// @Produce      text/event-stream
// @Param        request body common.TestLLMRequest true "System Prompt and User Prompt"
// @Success      200  {string}  stream
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /common/test/llm/stream [post]
func (h *LLMHandler) ChatCompletionStream(c *gin.Context) {
	var req common.TestLLMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client := global.LLM.GetClient()
	stream, err := client.CreateChatCompletionStream(
		c.Request.Context(),
		openai.ChatCompletionRequest{
			Model: openai.GPT3Dot5Turbo,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: req.SystemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: req.Prompt,
				},
			},
		},
	)

	if err != nil {
		global.Log.Error("LLM Stream Creation Failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer stream.Close()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	c.Stream(func(w io.Writer) bool {
		response, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return false
		}
		if err != nil {
			global.Log.Error("Stream Error", zap.Error(err))
			return false
		}

		if len(response.Choices) > 0 {
			c.SSEvent("message", response.Choices[0].Delta.Content)
		}
		return true
	})
}

// ClientChatCompletion handles LLM chat completion for clients (Non-streaming)
// @Summary      Client Chat Completion (Non-streaming)
// @Description  LLM chat completion for clients with rate limiting (Non-streaming)
// @Tags         Client
// @Accept       json
// @Produce      json
// @Param        request body common.TestLLMRequest true "System Prompt and User Prompt"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      429  {object}  map[string]string "Too Many Requests"
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/llm/chat [post]
func (h *LLMHandler) ClientChatCompletion(c *gin.Context) {
	h.ChatCompletion(c)
}

// ClientChatCompletionStream handles LLM chat completion for clients (Streaming)
// @Summary      Client Chat Completion (Streaming)
// @Description  LLM chat completion for clients with rate limiting (Streaming)
// @Tags         Client
// @Accept       json
// @Produce      text/event-stream
// @Param        request body common.TestLLMRequest true "System Prompt and User Prompt"
// @Success      200  {string}  stream
// @Failure      400  {object}  map[string]string
// @Failure      429  {object}  map[string]string "Too Many Requests"
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/llm/stream [post]
func (h *LLMHandler) ClientChatCompletionStream(c *gin.Context) {
	h.ChatCompletionStream(c)
}
