package common

import (
	"ASP/internal/global"
	"ASP/internal/model/common"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
)

type UploadService struct {
}

func NewUploadService() *UploadService {
	return &UploadService{}
}

// UploadFile handles file validation, path generation, and uploading to COS
func (s *UploadService) UploadFile(ctx context.Context, file *multipart.FileHeader, bizType common.BizType, refID string, userID uint, role string) (*common.UploadResponse, error) {
	// 0. Authorization & RefID handling
	if bizType == common.BizExampleAudio {
		// Only admin can upload examples
		if role != "admin" {
			return nil, fmt.Errorf("permission denied: only admin can upload examples")
		}
	}

	// 1. Validate file (Extension + Magic Number)
	if err := s.validateFile(file, bizType); err != nil {
		return nil, err
	}

	// 2. Generate COS Key
	key := s.generateKey(file.Filename, bizType, userID)

	// 3. Open file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// 4. Upload to COS
	url, err := global.COS.UploadFile(ctx, key, src)
	if err != nil {
		return nil, fmt.Errorf("failed to upload to COS: %w", err)
	}

	return &common.UploadResponse{
		URL: url,
		Key: key,
	}, nil
}

func (s *UploadService) validateFile(file *multipart.FileHeader, bizType common.BizType) error {
	ext := strings.ToLower(path.Ext(file.Filename))
	size := file.Size

	// Check Magic Number
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file for validation: %w", err)
	}
	// Read first 512 bytes
	buffer := make([]byte, 512)
	n, err := src.Read(buffer)
	src.Close() // Close immediately after read
	if err != nil && n == 0 {
		return fmt.Errorf("failed to read file header: %w", err)
	}
	contentType := http.DetectContentType(buffer[:n])

	switch bizType {
	case common.BizAgentAvatar:
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return fmt.Errorf("invalid file type for avatar: only .jpg, .jpeg, .png allowed")
		}
		if !strings.HasPrefix(contentType, "image/jpeg") && !strings.HasPrefix(contentType, "image/png") {
			return fmt.Errorf("content type mismatch: expected image, got %s", contentType)
		}
		limit := global.Config.Upload.AgentAvatarLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 2 * 1024 * 1024 // default 2MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	case common.BizAgentEmotion:
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return fmt.Errorf("invalid file type for emotion: only .jpg, .jpeg, .png allowed")
		}
		if !strings.HasPrefix(contentType, "image/jpeg") && !strings.HasPrefix(contentType, "image/png") {
			return fmt.Errorf("content type mismatch: expected image, got %s", contentType)
		}
		limit := global.Config.Upload.AgentEmotionLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 5 * 1024 * 1024 // default 5MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	case common.BizUserAudio:
		if ext != ".mp3" && ext != ".wav" && ext != ".m4a" {
			return fmt.Errorf("invalid file type for audio: only .mp3, .wav, .m4a allowed")
		}
		// audio/mpeg (mp3), audio/wav, audio/x-m4a, audio/mp4
		if !strings.HasPrefix(contentType, "audio/") && !strings.HasPrefix(contentType, "video/mp4") && contentType != "application/octet-stream" {
			// Note: strict audio checking can be tricky with DetectContentType as it often returns application/octet-stream for some audio
			// But we should at least block text/html etc.
			// For now, let's just log or be lenient if it's octet-stream, but strictly block images/html
			if strings.HasPrefix(contentType, "text/") || strings.HasPrefix(contentType, "image/") {
				return fmt.Errorf("content type mismatch: expected audio, got %s", contentType)
			}
		}
		limit := global.Config.Upload.UserAudioLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 20 * 1024 * 1024 // default 20MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	case common.BizExampleAudio:
		if ext != ".mp3" && ext != ".wav" {
			return fmt.Errorf("invalid file type for example audio: only .mp3, .wav allowed")
		}
		if !strings.HasPrefix(contentType, "audio/") && contentType != "application/octet-stream" {
			if strings.HasPrefix(contentType, "text/") || strings.HasPrefix(contentType, "image/") {
				return fmt.Errorf("content type mismatch: expected audio, got %s", contentType)
			}
		}
		limit := global.Config.Upload.ExampleAudioLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 10 * 1024 * 1024 // default 10MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	case common.BizBrandLogo:
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return fmt.Errorf("invalid file type for brand logo: only .jpg, .jpeg, .png allowed")
		}
		if !strings.HasPrefix(contentType, "image/jpeg") && !strings.HasPrefix(contentType, "image/png") {
			return fmt.Errorf("content type mismatch: expected image, got %s", contentType)
		}
		limit := global.Config.Upload.BrandLogoLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 2 * 1024 * 1024 // default 2MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	case common.BizDeviceModelImage:
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return fmt.Errorf("invalid file type for device model image: only .jpg, .jpeg, .png allowed")
		}
		if !strings.HasPrefix(contentType, "image/jpeg") && !strings.HasPrefix(contentType, "image/png") {
			return fmt.Errorf("content type mismatch: expected image, got %s", contentType)
		}
		limit := global.Config.Upload.DeviceModelImageLimitMB * 1024 * 1024
		if limit == 0 {
			limit = 5 * 1024 * 1024 // default 5MB
		}
		if size > limit {
			return fmt.Errorf("file size exceeds limit (%dMB)", limit/1024/1024)
		}
	default:
		return fmt.Errorf("unknown business type: %s", bizType)
	}
	return nil
}

func (s *UploadService) generateKey(filename string, bizType common.BizType, userID uint) string {
	ext := strings.ToLower(path.Ext(filename))
	uuidStr := uuid.New().String()

	switch bizType {
	case common.BizAgentAvatar:
		return fmt.Sprintf("users/%d/avatars/%s%s", userID, uuidStr, ext)
	case common.BizAgentEmotion:
		return fmt.Sprintf("users/%d/emotions/%s%s", userID, uuidStr, ext)
	case common.BizUserAudio:
		date := time.Now().Format("20060102")
		return fmt.Sprintf("users/%d/audio/%s/%s%s", userID, date, uuidStr, ext)
	case common.BizExampleAudio:
		return fmt.Sprintf("system/examples/audio/%s%s", uuidStr, ext)
	case common.BizBrandLogo:
		return fmt.Sprintf("brands/%d/logos/%s%s", userID, uuidStr, ext)
	case common.BizDeviceModelImage:
		return fmt.Sprintf("device-models/%d/images/%s%s", userID, uuidStr, ext)
	default:
		return fmt.Sprintf("others/%s%s", uuidStr, ext)
	}
}
