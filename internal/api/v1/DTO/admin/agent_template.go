package admin

import (
	"time"
)

type AgentTemplateCreateReq struct {
	AgentCode       *string `json:"agent_code" binding:"required"`
	AgentName       *string `json:"agent_name" binding:"required"`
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
	ChatHistoryConf int     `json:"chat_history_conf"`
	LangCode        *string `json:"lang_code"`
	Language        *string `json:"language"`
	Sort            *uint   `json:"sort"`
	Description     string  `json:"description"`
}

type AgentTemplateUpdateReq struct {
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
	ChatHistoryConf int     `json:"chat_history_conf"`
	LangCode        *string `json:"lang_code"`
	Language        *string `json:"language"`
	Sort            *uint   `json:"sort"`
	Description     string  `json:"description"`
}

type AgentTemplateResp struct {
	ID              string     `json:"id"`
	AgentCode       *string    `json:"agent_code"`
	AgentName       *string    `json:"agent_name"`
	AsrModelID      *string    `json:"asr_model_id"`
	VadModelID      *string    `json:"vad_model_id"`
	LlmModelID      *string    `json:"llm_model_id"`
	VllmModelID     *string    `json:"vllm_model_id"`
	TtsModelID      *string    `json:"tts_model_id"`
	TtsVoiceID      *string    `json:"tts_voice_id"`
	MemModelID      *string    `json:"mem_model_id"`
	IntentModelID   *string    `json:"intent_model_id"`
	SystemPrompt    *string    `json:"system_prompt"`
	SummaryMemory   *string    `json:"summary_memory"`
	ChatHistoryConf int        `json:"chat_history_conf"`
	LangCode        *string    `json:"lang_code"`
	Language        *string    `json:"language"`
	Sort            *uint      `json:"sort"`
	Creator         *int64     `json:"creator"`
	CreatedAt       *time.Time `json:"created_at"`
	Updater         *int64     `json:"updater"`
	UpdatedAt       *time.Time `json:"updated_at"`
	Description     string     `json:"description"`
}
