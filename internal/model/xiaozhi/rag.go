package xiaozhi

import "time"

type AiRagDataset struct {
	ID          string     `gorm:"primaryKey;type:varchar(32);comment:唯一标识" json:"id"`
	DatasetID   string     `gorm:"type:varchar(64);not null;uniqueIndex:uk_dataset_id;comment:知识库ID" json:"dataset_id"`
	RagModelID  *string    `gorm:"type:varchar(64);comment:RAG模型配置ID" json:"rag_model_id"`
	Name        string     `gorm:"type:varchar(100);not null;comment:知识库名称" json:"name"`
	Description *string    `gorm:"type:text;comment:知识库描述" json:"description"`
	Status      *int       `gorm:"type:tinyint(1);default:1;comment:状态：0停用 1启用;index:idx_ai_rag_dataset_status" json:"status"`
	Creator     *int64     `gorm:"type:bigint;comment:创建者;index:idx_ai_rag_dataset_creator" json:"creator"`
	CreatedAt   *time.Time `gorm:"type:datetime;comment:创建时间;index:idx_ai_rag_dataset_created_at" json:"created_at"`
	Updater     *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdatedAt   *time.Time `gorm:"type:datetime;comment:更新时间" json:"updated_at"`
}

func (AiRagDataset) TableName() string {
	return "ai_rag_dataset"
}
