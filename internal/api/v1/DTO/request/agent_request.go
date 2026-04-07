package request

type AgentCreateRequest struct {
	AgentCode       string `json:"agent_code" binding:"required"`
	AgentName       string `json:"agent_name" binding:"required"`
	AsrModelID      string `json:"asr_model_id"`
	VadModelID      string `json:"vad_model_id"`
	LlmModelID      string `json:"llm_model_id"`
	VllmModelID     string `json:"vllm_model_id"`
	TtsModelID      string `json:"tts_model_id"`
	TtsVoiceID      string `json:"tts_voice_id"`
	MemModelID      string `json:"mem_model_id"`
	IntentModelID   string `json:"intent_model_id"`
	SystemPrompt    string `json:"system_prompt"`
	SummaryMemory   string `json:"summary_memory"`
	ChatHistoryConf int    `json:"chat_history_conf"`
	LangCode        string `json:"lang_code"`
	Language        string `json:"language"`
	Sort            uint   `json:"sort"`
	Extra           string `json:"extra"`
	AvatarURL       string `json:"avatar_url"`
	Emotion         string `json:"emotion"`
}

type AgentUpdateRequest struct {
	AgentCode       *string `json:"agent_code"`
	AgentName       *string `json:"agent_name"`
	AsrModelID      *string `json:"asr_model_id"`
	VadModelID      *string `json:"vad_model_id"`
	LlmModelID      *string `json:"llm_model_id"`
	VllmModelID     *string `json:"vllm_model_id"`
	TtsModelID      *string `json:"tts_model_id"`
	TtsVoiceID      *string `json:"tts_voice_id"`
	MemModelID      *string `json:"mem_model_id"`
	IntentModelID   *string `json:"intent_model_id"`
	SystemPrompt    *string `json:"system_prompt"`
	SummaryMemory   *string `json:"summary_memory"`
	ChatHistoryConf *int    `json:"chat_history_conf"`
	LangCode        *string `json:"lang_code"`
	Language        *string `json:"language"`
	Sort            *uint   `json:"sort"`
	Extra           *string `json:"extra"`
	AvatarURL       *string `json:"avatar_url"`
	Emotion         *string `json:"emotion"`
}
