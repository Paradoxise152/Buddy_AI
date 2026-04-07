package xiaozhi

import (
	"time"

	"gorm.io/gorm"
)

type AiAgent struct {
	ID              string     `gorm:"primaryKey;type:varchar(32);comment:智能体唯一标识" json:"id"`
	UserID          *int64     `gorm:"type:bigint;comment:所属用户 ID;index:idx_ai_agent_user_id" json:"user_id"`
	AgentCode       *string    `gorm:"type:varchar(36);comment:智能体编码" json:"agent_code"`
	AgentName       *string    `gorm:"type:varchar(64);comment:智能体名称" json:"agent_name"`
	AsrModelID      *string    `gorm:"type:varchar(32);comment:语音识别模型标识" json:"asr_model_id"`
	VadModelID      *string    `gorm:"type:varchar(64);comment:语音活动检测标识" json:"vad_model_id"`
	LlmModelID      *string    `gorm:"type:varchar(32);comment:大语言模型标识" json:"llm_model_id"`
	VllmModelID     *string    `gorm:"type:varchar(32);default:VLLM_ChatGLMVLLM;comment:视觉模型标识" json:"vllm_model_id"`
	TtsModelID      *string    `gorm:"type:varchar(32);comment:语音合成模型标识" json:"tts_model_id"`
	TtsVoiceID      *string    `gorm:"type:varchar(32);comment:音色标识" json:"tts_voice_id"`
	MemModelID      *string    `gorm:"type:varchar(32);comment:记忆模型标识" json:"mem_model_id"`
	IntentModelID   *string    `gorm:"type:varchar(32);comment:意图模型标识" json:"intent_model_id"`
	SystemPrompt    *string    `gorm:"type:text;comment:角色设定参数" json:"system_prompt"`
	SummaryMemory   *string    `gorm:"type:text;comment:总结记忆" json:"summary_memory"`
	ChatHistoryConf int        `gorm:"type:tinyint;not null;default:0;comment:聊天记录配置（0不记录 1仅记录文本 2记录文本和语音）" json:"chat_history_conf"`
	LangCode        *string    `gorm:"type:varchar(10);comment:语言编码" json:"lang_code"`
	Language        *string    `gorm:"type:varchar(10);comment:交互语种" json:"language"`
	Sort            *uint      `gorm:"type:int unsigned;default:0;comment:排序权重" json:"sort"`
	Creator         *int64     `gorm:"type:bigint;comment:创建者 ID" json:"creator"`
	CreatedAt       *time.Time `gorm:"type:datetime;comment:创建时间" json:"created_at"`
	Updater         *int64     `gorm:"type:bigint;comment:更新者 ID" json:"updater"`
	UpdatedAt       *time.Time `gorm:"type:datetime;comment:更新时间" json:"updated_at"`
}

func (AiAgent) TableName() string {
	return "ai_agent"
}

type AiAgentTemplate struct {
	ID              string         `gorm:"primaryKey;type:varchar(32);comment:智能体唯一标识" json:"id"`
	AgentCode       *string        `gorm:"type:varchar(36);comment:智能体编码" json:"agent_code"`
	AgentName       *string        `gorm:"type:varchar(64);comment:智能体名称" json:"agent_name"`
	AsrModelID      *string        `gorm:"type:varchar(32);comment:语音识别模型标识" json:"asr_model_id"`
	VadModelID      *string        `gorm:"type:varchar(64);comment:语音活动检测标识" json:"vad_model_id"`
	LlmModelID      *string        `gorm:"type:varchar(32);comment:大语言模型标识" json:"llm_model_id"`
	VllmModelID     *string        `gorm:"type:varchar(32);default:VLLM_ChatGLMVLLM;comment:视觉模型标识" json:"vllm_model_id"`
	TtsModelID      *string        `gorm:"type:varchar(32);comment:语音合成模型标识" json:"tts_model_id"`
	TtsVoiceID      *string        `gorm:"type:varchar(32);comment:音色标识" json:"tts_voice_id"`
	MemModelID      *string        `gorm:"type:varchar(32);comment:记忆模型标识" json:"mem_model_id"`
	IntentModelID   *string        `gorm:"type:varchar(32);comment:意图模型标识" json:"intent_model_id"`
	SystemPrompt    *string        `gorm:"type:text;comment:角色设定参数" json:"system_prompt"`
	SummaryMemory   *string        `gorm:"type:text;comment:总结记忆" json:"summary_memory"`
	ChatHistoryConf int            `gorm:"type:tinyint;not null;default:0;comment:聊天记录配置（0不记录 1仅记录文本 2记录文本和语音）" json:"chat_history_conf"`
	LangCode        *string        `gorm:"type:varchar(10);comment:语言编码" json:"lang_code"`
	Language        *string        `gorm:"type:varchar(10);comment:交互语种" json:"language"`
	Sort            *uint          `gorm:"type:int unsigned;default:0;comment:排序权重" json:"sort"`
	Creator         *int64         `gorm:"type:bigint;comment:创建者 ID" json:"creator"`
	CreatedAt       *time.Time     `gorm:"type:datetime;comment:创建时间" json:"created_at"`
	Updater         *int64         `gorm:"type:bigint;comment:更新者 ID" json:"updater"`
	UpdatedAt       *time.Time     `gorm:"type:datetime;comment:更新时间" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (AiAgentTemplate) TableName() string {
	return "ai_agent_template"
}

type AiAgentContextProvider struct {
	ID               string     `gorm:"primaryKey;type:varchar(32);comment:主键" json:"id"`
	AgentID          string     `gorm:"type:varchar(32);not null;comment:智能体ID;index:idx_agent_id" json:"agent_id"`
	ContextProviders string     `gorm:"type:json;comment:上下文源配置" json:"context_providers"`
	Creator          *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreatedAt        *time.Time `gorm:"type:datetime;comment:创建时间" json:"created_at"`
	Updater          *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdatedAt        *time.Time `gorm:"type:datetime;comment:更新时间" json:"updated_at"`
}

func (AiAgentContextProvider) TableName() string {
	return "ai_agent_context_provider"
}

type AiAgentPluginMapping struct {
	ID        int64  `gorm:"primaryKey;autoIncrement;type:bigint;comment:主键" json:"id"`
	AgentID   string `gorm:"type:varchar(32);not null;uniqueIndex:uk_agent_provider;comment:智能体ID" json:"agent_id"`
	PluginID  string `gorm:"type:varchar(32);not null;uniqueIndex:uk_agent_provider;comment:插件ID" json:"plugin_id"`
	ParamInfo string `gorm:"type:json;not null;comment:参数信息" json:"param_info"`
}

func (AiAgentPluginMapping) TableName() string {
	return "ai_agent_plugin_mapping"
}
