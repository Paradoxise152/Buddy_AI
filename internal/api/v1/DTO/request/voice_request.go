package request

import (
	DTO "ASP/internal/api/v1/DTO/common"
)

type CreateVoiceRequest struct {
	TtsModelID     string `json:"tts_model_id" binding:"required"`
	Name           string `json:"name" binding:"required"`
	TtsVoice       string `json:"tts_voice" binding:"required"`
	Languages      string `json:"languages"`
	VoiceDemo      string `json:"voice_demo"`
	PreviewAudio   string `json:"preview_audio"`
	Remark         string `json:"remark"`
	ReferenceAudio string `json:"reference_audio"`
	ReferenceText  string `json:"reference_text"`
	Sort           uint   `json:"sort"`
	Status         int    `json:"status"`
}

type UpdateVoiceRequest struct {
	ID             string `json:"id"`
	TtsModelID     string `json:"tts_model_id"`
	Name           string `json:"name"`
	TtsVoice       string `json:"tts_voice"`
	Languages      string `json:"languages"`
	VoiceDemo      string `json:"voice_demo"`
	PreviewAudio   string `json:"preview_audio"`
	Remark         string `json:"remark"`
	ReferenceAudio string `json:"reference_audio"`
	ReferenceText  string `json:"reference_text"`
	Sort           uint   `json:"sort"`
	Status         int    `json:"status"`
}

type ListVoiceRequest struct {
	DTO.PaginationRequest
	TtsModelID string `form:"tts_model_id"`
}
