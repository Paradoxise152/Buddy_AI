package response

import "time"

type AgentDetail struct {
	ID              string
	UserID          *int64
	AgentCode       *string
	AgentName       *string
	AsrModelID      *string
	VadModelID      *string
	LlmModelID      *string
	VllmModelID     *string
	TtsModelID      *string
	TtsVoiceID      *string
	MemModelID      *string
	IntentModelID   *string
	SystemPrompt    *string
	SummaryMemory   *string
	ChatHistoryConf int
	LangCode        *string
	Language        *string
	Sort            *uint
	Creator         *int64
	CreatedAt       *time.Time
	Updater         *int64
	UpdatedAt       *time.Time
	Extra           string
	AvatarURL       string
	Emotion         string
	AuditStatus     int
	Manufacturer    *ManufacturerInfo
	VoiceInfo       *VoiceInfo
}

type ManufacturerInfo struct {
	ClientID   uint
	ClientName string
}

type VoiceInfo struct {
	ID   string
	Name string
}

type AgentSummary struct {
	ID        string
	AgentName *string
	AgentCode *string
	LangCode  *string
	Language  *string
	AvatarURL *string
}
