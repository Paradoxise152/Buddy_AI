package initialize

import (
	"ASP/internal/global"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"

	"go.uber.org/zap"
)

func SyncTtsVoiceExtra() error {
	var missingIDs []string

	subQuery := global.DB.Model(&manage.TtsVoiceExtra{}).Select("voice_id")
	if err := global.DB.Model(&xiaozhi.AiTtsVoice{}).
		Where("id NOT IN (?)", subQuery).
		Pluck("id", &missingIDs).Error; err != nil {
		return err
	}

	if len(missingIDs) == 0 {
		global.Log.Info("Tts voice extra sync skipped: no missing records")
		return nil
	}

	extras := make([]manage.TtsVoiceExtra, 0, len(missingIDs))
	for _, id := range missingIDs {
		extras = append(extras, manage.TtsVoiceExtra{
			VoiceID: id,
			Status:  1,
		})
	}

	if err := global.DB.Create(&extras).Error; err != nil {
		return err
	}

	global.Log.Info("Tts voice extra records created", zap.Int("count", len(extras)))
	return nil
}
