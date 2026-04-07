package response

import "time"

type VoiceResponse struct {
	ID             string    `json:"id"`
	TtsModelID     string    `json:"tts_model_id"`
	TtsModelName   string    `json:"tts_model_name,omitempty"`
	Name           string    `json:"name"`
	TtsVoice       string    `json:"tts_voice"`
	Languages      string    `json:"languages"`
	VoiceDemo      string    `json:"voice_demo"`
	PreviewAudio   string    `json:"preview_audio"`
	Remark         string    `json:"remark"`
	Status         int       `json:"status"`
	ReferenceAudio string    `json:"reference_audio"`
	ReferenceText  string    `json:"reference_text"`
	Sort           uint      `json:"sort"`
	CreateDate     time.Time `json:"create_date"`
	UpdateDate     time.Time `json:"update_date"`
}
