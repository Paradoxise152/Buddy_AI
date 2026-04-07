package manage

import (
	xiaozhi "ASP/internal/model/xiaozhi"

	"gorm.io/gorm"
)

type AgentExtra struct {
	gorm.Model
	AgentID   string          `json:"agent_id" gorm:"type:varchar(32);not null;index"`
	Agent     xiaozhi.AiAgent `json:"agent" gorm:"foreignKey:AgentID;references:ID;comment:智能体"`
	Extra     string          `json:"extra" gorm:"type:text;comment:额外信息（暂时）"`
	AvatarURL string          `json:"avatar_url" gorm:"type:varchar(255);comment:头像URL"`
	Emotion   string          `json:"emotion" gorm:"type:varchar(8192);comment:表情元数据"`
	// AuditStatus 1:审核中 2:通过 3:拒绝
	AuditStatus int `json:"audit_status" gorm:"type:int;default:1;comment:1:审核中 2:通过 3:拒绝"`
}

type Agent struct {
	xiaozhi.AiAgent
	AgentExtra
}

func (AgentExtra) TableName() string {
	return "asp_agent_extras"
}

type AgentTemplateExtra struct {
	gorm.Model
	TemplateID  string `gorm:"type:varchar(32);not null;index"`
	Description string `gorm:"type:text;comment:描述"`
}

func (AgentTemplateExtra) TableName() string {
	return "asp_agent_template_extras"
}

type AiAgentTemplate struct {
	xiaozhi.AiAgentTemplate
	AgentTemplateExtra
}
