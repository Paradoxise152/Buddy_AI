package DTO

type TestLLMRequest struct {
	SystemPrompt string `json:"system_prompt" binding:"required"`
	Prompt       string `json:"prompt" binding:"required"`
}
