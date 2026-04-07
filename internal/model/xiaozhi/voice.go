package xiaozhi

import "time"

type AiAgentVoicePrint struct {
	ID         string     `gorm:"primaryKey;type:varchar(32);comment:声纹ID" json:"id"`
	AgentID    string     `gorm:"type:varchar(32);not null;comment:关联的智能体ID" json:"agent_id"`
	SourceName string     `gorm:"type:varchar(50);not null;comment:声纹来源的人的姓名" json:"source_name"`
	Introduce  *string    `gorm:"type:varchar(200);comment:描述声纹来源的这个人" json:"introduce"`
	CreateDate *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Creator    *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	UpdateDate *time.Time `gorm:"type:datetime;comment:修改时间" json:"update_date"`
	Updater    *int64     `gorm:"type:bigint;comment:修改者" json:"updater"`
	AudioID    string     `gorm:"type:varchar(32);not null;comment:音频ID" json:"audio_id"`
}

func (AiAgentVoicePrint) TableName() string {
	return "ai_agent_voice_print"
}

type AiVoiceClone struct {
	ID          string     `gorm:"primaryKey;type:varchar(32);comment:唯一标识" json:"id"`
	Name        *string    `gorm:"type:varchar(64);comment:声音名称" json:"name"`
	ModelID     *string    `gorm:"type:varchar(32);comment:模型id;index:idx_ai_voice_clone_user_id_model_id_train_status;index:idx_ai_voice_clone_model_id_voice_id" json:"model_id"`
	VoiceID     *string    `gorm:"type:varchar(32);comment:声音id;index:idx_ai_voice_clone_voice_id;index:idx_ai_voice_clone_model_id_voice_id" json:"voice_id"`
	UserID      *int64     `gorm:"type:bigint;comment:用户 ID（关联用户表）;index:idx_ai_voice_clone_user_id;index:idx_ai_voice_clone_user_id_model_id_train_status" json:"user_id"`
	Voice       []byte     `gorm:"type:longblob;comment:声音" json:"voice"`
	TrainStatus *int       `gorm:"type:tinyint(1);default:0;comment:训练状态：0待训练 1训练中 2训练成功 3训练失败;index:idx_ai_voice_clone_user_id_model_id_train_status" json:"train_status"`
	TrainError  *string    `gorm:"type:varchar(255);comment:训练错误原因" json:"train_error"`
	Creator     *int64     `gorm:"type:bigint;comment:创建者 ID" json:"creator"`
	CreateDate  *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
}

func (AiVoiceClone) TableName() string {
	return "ai_voice_clone"
}

type AiVoiceprint struct {
	ID          string     `gorm:"primaryKey;type:varchar(32);comment:声纹唯一标识" json:"id"`
	Name        *string    `gorm:"type:varchar(64);comment:声纹名称" json:"name"`
	UserID      *int64     `gorm:"type:bigint;comment:用户 ID（关联用户表）" json:"user_id"`
	AgentID     *string    `gorm:"type:varchar(32);comment:关联智能体 ID" json:"agent_id"`
	AgentCode   *string    `gorm:"type:varchar(36);comment:关联智能体编码" json:"agent_code"`
	AgentName   *string    `gorm:"type:varchar(36);comment:关联智能体名称" json:"agent_name"`
	Description *string    `gorm:"type:varchar(255);comment:声纹描述" json:"description"`
	Embedding   *string    `gorm:"type:longtext;comment:声纹特征向量（JSON 数组格式）" json:"embedding"`
	Memory      *string    `gorm:"type:text;comment:关联记忆数据" json:"memory"`
	Sort        *uint      `gorm:"type:int unsigned;default:0;comment:排序权重" json:"sort"`
	Creator     *int64     `gorm:"type:bigint;comment:创建者 ID" json:"creator"`
	CreatedAt   *time.Time `gorm:"type:datetime;comment:创建时间" json:"created_at"`
	Updater     *int64     `gorm:"type:bigint;comment:更新者 ID" json:"updater"`
	UpdatedAt   *time.Time `gorm:"type:datetime;comment:更新时间" json:"updated_at"`
}

func (AiVoiceprint) TableName() string {
	return "ai_voiceprint"
}

type AiTtsVoice struct {
	ID             string     `gorm:"primaryKey;type:varchar(32);comment:主键" json:"id"`
	TtsModelID     *string    `gorm:"type:varchar(32);comment:对应 TTS 模型主键;index:idx_ai_tts_voice_tts_model_id" json:"tts_model_id"`
	Name           *string    `gorm:"type:varchar(20);comment:音色名称" json:"name"`
	TtsVoice       *string    `gorm:"type:varchar(50);comment:音色编码" json:"tts_voice"`
	Languages      *string    `gorm:"type:varchar(50);comment:语言" json:"languages"`
	VoiceDemo      *string    `gorm:"type:varchar(500);comment:音色 Demo" json:"voice_demo"`
	Remark         *string    `gorm:"type:varchar(255);comment:备注" json:"remark"`
	ReferenceAudio *string    `gorm:"type:varchar(500);comment:参考音频路径" json:"reference_audio"`
	ReferenceText  *string    `gorm:"type:varchar(500);comment:参考文本" json:"reference_text"`
	Sort           *uint      `gorm:"type:int unsigned;default:0;comment:排序" json:"sort"`
	Creator        *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate     *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater        *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate     *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (AiTtsVoice) TableName() string {
	return "ai_tts_voice"
}
