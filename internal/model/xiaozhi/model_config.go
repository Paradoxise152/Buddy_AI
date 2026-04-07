package xiaozhi

import "time"

type AiModelConfig struct {
	ID         string     `gorm:"primaryKey;type:varchar(32);comment:主键" json:"id"`
	ModelType  *string    `gorm:"type:varchar(20);comment:模型类型(Memory/ASR/VAD/LLM/TTS);index:idx_ai_model_config_model_type" json:"model_type"`
	ModelCode  *string    `gorm:"type:varchar(50);comment:模型编码(如AliLLM、DoubaoTTS)" json:"model_code"`
	ModelName  *string    `gorm:"type:varchar(50);comment:模型名称" json:"model_name"`
	IsDefault  *int       `gorm:"type:tinyint(1);default:0;comment:是否默认配置(0否 1是)" json:"is_default"`
	IsEnabled  *int       `gorm:"type:tinyint(1);default:0;comment:是否启用" json:"is_enabled"`
	ConfigJson *string    `gorm:"type:json;comment:模型配置(JSON格式)" json:"config_json"`
	DocLink    *string    `gorm:"type:varchar(200);comment:官方文档链接" json:"doc_link"`
	Remark     *string    `gorm:"type:text;comment:备注" json:"remark"`
	Sort       *uint      `gorm:"type:int unsigned;default:0;comment:排序" json:"sort"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater    *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (AiModelConfig) TableName() string {
	return "ai_model_config"
}

type AiModelProvider struct {
	ID           string     `gorm:"primaryKey;type:varchar(32);comment:主键" json:"id"`
	ModelType    *string    `gorm:"type:varchar(20);comment:模型类型(Memory/ASR/VAD/LLM/TTS);index:idx_ai_model_provider_model_type" json:"model_type"`
	ProviderCode *string    `gorm:"type:varchar(50);comment:供应器类型" json:"provider_code"`
	Name         *string    `gorm:"type:varchar(50);comment:供应器名称" json:"name"`
	Fields       *string    `gorm:"type:json;comment:供应器字段列表(JSON格式)" json:"fields"`
	Sort         *uint      `gorm:"type:int unsigned;default:0;comment:排序" json:"sort"`
	Creator      *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate   *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater      *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate   *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (AiModelProvider) TableName() string {
	return "ai_model_provider"
}
