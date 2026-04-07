package request

type ClientAgentCreateRequest struct {
	AgentName    string `json:"agent_name" binding:"required"`
	SystemPrompt string `json:"system_prompt"`
	TtsVoiceID   string `json:"tts_voice_id"`
	AvatarURL    string `json:"avatar_url"`
	Emotion      string `json:"emotion"`
}

type ClientAgentUpdateRequest struct {
	AgentName    string `json:"agent_name"`
	SystemPrompt string `json:"system_prompt"`
	TtsVoiceID   string `json:"tts_voice_id"`
	AvatarURL    string `json:"avatar_url"`
	Emotion      string `json:"emotion"`
}
