package response

import "time"

type AgentDetail struct {
	ID              string            `json:"id"`
	UserID          *int64            `json:"user_id"`
	AgentCode       *string           `json:"agent_code"`
	AgentName       *string           `json:"agent_name"`
	AsrModelID      *string           `json:"asr_model_id"`
	VadModelID      *string           `json:"vad_model_id"`
	LlmModelID      *string           `json:"llm_model_id"`
	VllmModelID     *string           `json:"vllm_model_id"`
	TtsModelID      *string           `json:"tts_model_id"`
	TtsVoiceID      *string           `json:"tts_voice_id"`
	MemModelID      *string           `json:"mem_model_id"`
	IntentModelID   *string           `json:"intent_model_id"`
	SystemPrompt    *string           `json:"system_prompt"`
	SummaryMemory   *string           `json:"summary_memory"`
	ChatHistoryConf int               `json:"chat_history_conf"`
	LangCode        *string           `json:"lang_code"`
	Language        *string           `json:"language"`
	Sort            *uint             `json:"sort"`
	Creator         *int64            `json:"creator"`
	CreatedAt       *time.Time        `json:"created_at"`
	Updater         *int64            `json:"updater"`
	UpdatedAt       *time.Time        `json:"updated_at"`
	Extra           string            `json:"extra"`
	AvatarURL       string            `json:"avatar_url"`
	Emotion         string            `json:"emotion"`
	AuditStatus     int               `json:"audit_status"`
	Manufacturer    *ManufacturerInfo `json:"manufacturer"`
	VoiceInfo       *VoiceInfo        `json:"voice_info"`
}

type ManufacturerInfo struct {
	ClientID   uint   `json:"client_id"`
	ClientName string `json:"client_name"`
}

type VoiceInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AgentSummary struct {
	ID        string  `json:"id"`
	AgentName *string `json:"agent_name"`
	AgentCode *string `json:"agent_code"`
	LangCode  *string `json:"lang_code"`
	Language  *string `json:"language"`
	AvatarURL *string `json:"avatar_url"`
}
