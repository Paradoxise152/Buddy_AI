package common

type BizType string

const (
	BizAgentAvatar      BizType = "agent_avatar"
	BizAgentEmotion     BizType = "agent_emotion"
	BizUserAudio        BizType = "user_audio"
	BizExampleAudio     BizType = "example_audio"
	BizBrandLogo        BizType = "brand_logo"
	BizDeviceModelImage BizType = "device_model_image"
)

type UploadResponse struct {
	URL string `json:"url"`
	Key string `json:"key"`
}
