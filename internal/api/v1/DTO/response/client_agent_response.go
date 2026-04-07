package response

import "time"

type ClientAgentDetail struct {
	ID           string     `json:"id"`
	AgentName    *string    `json:"agent_name"`
	SystemPrompt *string    `json:"system_prompt"`
	TtsVoiceID   *string    `json:"tts_voice_id"`
	AvatarURL    *string    `json:"avatar_url"`
	Emotion      *string    `json:"emotion"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
	AuditStatus  int        `json:"audit_status"`
}
