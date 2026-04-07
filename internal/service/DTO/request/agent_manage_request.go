package request

type AgentCreateRequest struct {
	AgentCode       string
	AgentName       string
	AsrModelID      string
	VadModelID      string
	LlmModelID      string
	VllmModelID     string
	TtsModelID      string
	TtsVoiceID      string
	MemModelID      string
	IntentModelID   string
	SystemPrompt    string
	SummaryMemory   string
	ChatHistoryConf int
	LangCode        string
	Language        string
	Sort            uint
	Extra           string
	AvatarURL       string
	Emotion         string
	Creator         int64
}

type AgentUpdateRequest struct {
	ID              string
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
	ChatHistoryConf *int
	LangCode        *string
	Language        *string
	Sort            *uint
	Extra           *string
	AvatarURL       *string
	Emotion         *string
	Updater         int64
}
