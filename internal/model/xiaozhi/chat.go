package xiaozhi

import "time"

type AiAgentChatAudio struct {
	ID    string `gorm:"primaryKey;type:varchar(32);comment:主键ID" json:"id"`
	Audio []byte `gorm:"type:longblob;comment:音频opus数据" json:"audio"`
}

func (AiAgentChatAudio) TableName() string {
	return "ai_agent_chat_audio"
}

type AiAgentChatHistory struct {
	ID         int64     `gorm:"primaryKey;autoIncrement;type:bigint;comment:主键ID" json:"id"`
	MacAddress *string   `gorm:"type:varchar(50);comment:MAC地址;index:idx_ai_agent_chat_history_mac" json:"mac_address"`
	AgentID    *string   `gorm:"type:varchar(32);comment:智能体id;index:idx_ai_agent_chat_history_agent_id;index:idx_ai_agent_chat_history_agent_session_created" json:"agent_id"`
	SessionID  *string   `gorm:"type:varchar(50);comment:会话ID;index:idx_ai_agent_chat_history_session_id;index:idx_ai_agent_chat_history_agent_session_created" json:"session_id"`
	ChatType   *int      `gorm:"type:tinyint;comment:消息类型: 1-用户, 2-智能体" json:"chat_type"`
	Content    *string   `gorm:"type:varchar(1024);comment:聊天内容" json:"content"`
	AudioID    *string   `gorm:"type:varchar(32);comment:音频ID;index:idx_ai_agent_chat_history_audio_id" json:"audio_id"`
	CreatedAt  time.Time `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);comment:创建时间;index:idx_ai_agent_chat_history_agent_session_created" json:"created_at"`
	UpdatedAt  time.Time `gorm:"type:datetime(3);not null;default:CURRENT_TIMESTAMP(3);comment:更新时间" json:"updated_at"`
}

func (AiAgentChatHistory) TableName() string {
	return "ai_agent_chat_history"
}
