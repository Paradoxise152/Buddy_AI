package manage

import (
	"ASP/internal/model/xiaozhi"

	"gorm.io/gorm"
)

type TtsVoiceExtra struct {
	gorm.Model
	VoiceID      string `gorm:"type:varchar(32);not null;index"`
	PreviewAudio string `gorm:"type:varchar(500);comment:试听音频"`
	Status       int    `gorm:"type:tinyint;default:1;comment:状态 1:启用 2:禁用" json:"status"`
}

func (TtsVoiceExtra) TableName() string {
	return "asp_tts_voice_extra"
}

type AiTtsVoice struct {
	xiaozhi.AiTtsVoice
	TtsVoiceExtra
}
