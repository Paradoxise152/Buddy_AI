package xiaozhi

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTtsModelNotFound = errors.New("TTS model not found")
	ErrInvalidModelType = errors.New("invalid model type, must be TTS")
	ErrVoiceNotFound    = errors.New("voice not found")
)

type VoiceService interface {
	Create(ctx context.Context, req request.CreateVoiceRequest) (*response.VoiceResponse, error)
	Update(ctx context.Context, req request.UpdateVoiceRequest) error
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (*response.VoiceResponse, error)
	List(ctx context.Context, req request.ListVoiceRequest) (*DTO.PageResult[response.VoiceResponse], error)
	Enable(ctx context.Context, id string) error
	Disable(ctx context.Context, id string) error
}

type voiceService struct {
	voiceRepo       repo.AiTtsVoiceRepo
	modelConfigRepo repo.AiModelConfigRepo
}

func NewVoiceService(vr repo.AiTtsVoiceRepo, mcr repo.AiModelConfigRepo) VoiceService {
	return &voiceService{
		voiceRepo:       vr,
		modelConfigRepo: mcr,
	}
}

func (s *voiceService) Create(ctx context.Context, req request.CreateVoiceRequest) (*response.VoiceResponse, error) {
	// Validate TTS Model
	modelConfig, err := s.modelConfigRepo.GetByID(ctx, req.TtsModelID)
	if err != nil {
		return nil, ErrTtsModelNotFound
	}
	if modelConfig.ModelType == nil || *modelConfig.ModelType != "TTS" {
		return nil, ErrInvalidModelType
	}

	// Create Voice
	id := strings.ReplaceAll(uuid.New().String(), "-", "")
	now := time.Now()

	voice := &manage.AiTtsVoice{
		AiTtsVoice: xiaozhi.AiTtsVoice{
			ID:             id,
			TtsModelID:     &req.TtsModelID,
			Name:           &req.Name,
			TtsVoice:       &req.TtsVoice,
			Languages:      &req.Languages,
			VoiceDemo:      &req.VoiceDemo,
			Remark:         &req.Remark,
			ReferenceAudio: &req.ReferenceAudio,
			ReferenceText:  &req.ReferenceText,
			Sort:           &req.Sort,
			CreateDate:     &now,
			UpdateDate:     &now,
		},
		TtsVoiceExtra: manage.TtsVoiceExtra{
			VoiceID:      id,
			PreviewAudio: req.PreviewAudio,
			Status:       req.Status,
		},
	}

	if voice.TtsVoiceExtra.Status == 0 {
		voice.TtsVoiceExtra.Status = 1
	}

	if err := s.voiceRepo.Create(ctx, voice); err != nil {
		return nil, err
	}

	modelName := ""
	if modelConfig.ModelName != nil {
		modelName = *modelConfig.ModelName
	}

	return s.toResponse(voice, modelName), nil
}

func (s *voiceService) Update(ctx context.Context, req request.UpdateVoiceRequest) error {
	voice, err := s.voiceRepo.GetByID(ctx, req.ID)
	if err != nil {
		return ErrVoiceNotFound
	}

	if req.TtsModelID != "" && (voice.TtsModelID == nil || req.TtsModelID != *voice.TtsModelID) {
		modelConfig, err := s.modelConfigRepo.GetByID(ctx, req.TtsModelID)
		if err != nil {
			return ErrTtsModelNotFound
		}
		if modelConfig.ModelType == nil || *modelConfig.ModelType != "TTS" {
			return ErrInvalidModelType
		}
		voice.TtsModelID = &req.TtsModelID
	}

	if req.Name != "" {
		voice.Name = &req.Name
	}
	if req.TtsVoice != "" {
		voice.TtsVoice = &req.TtsVoice
	}
	if req.Languages != "" {
		voice.Languages = &req.Languages
	}
	if req.VoiceDemo != "" {
		voice.VoiceDemo = &req.VoiceDemo
	}
	if req.PreviewAudio != "" {
		voice.PreviewAudio = req.PreviewAudio
	}
	if req.Status != 0 {
		voice.Status = req.Status
	}
	if req.Remark != "" {
		voice.Remark = &req.Remark
	}
	if req.ReferenceAudio != "" {
		voice.ReferenceAudio = &req.ReferenceAudio
	}
	if req.ReferenceText != "" {
		voice.ReferenceText = &req.ReferenceText
	}
	if req.Sort != 0 {
		voice.Sort = &req.Sort
	}

	now := time.Now()
	voice.UpdateDate = &now

	return s.voiceRepo.Update(ctx, voice)
}

func (s *voiceService) Enable(ctx context.Context, id string) error {
	return s.voiceRepo.UpdateStatus(ctx, id, 1)
}

func (s *voiceService) Disable(ctx context.Context, id string) error {
	return s.voiceRepo.UpdateStatus(ctx, id, 2)
}

func (s *voiceService) Delete(ctx context.Context, id string) error {
	return s.voiceRepo.Delete(ctx, id)
}

func (s *voiceService) Get(ctx context.Context, id string) (*response.VoiceResponse, error) {
	voice, err := s.voiceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrVoiceNotFound
	}

	var modelName string
	if voice.TtsModelID != nil {
		mc, _ := s.modelConfigRepo.GetByID(ctx, *voice.TtsModelID)
		if mc != nil && mc.ModelName != nil {
			modelName = *mc.ModelName
		}
	}

	return s.toResponse(voice, modelName), nil
}

func (s *voiceService) List(ctx context.Context, req request.ListVoiceRequest) (*DTO.PageResult[response.VoiceResponse], error) {
	var voices []manage.AiTtsVoice
	var total int64
	var err error

	if req.TtsModelID != "" {
		voices, total, err = s.voiceRepo.ListByModelID(ctx, req.TtsModelID, req.ToModel())
	} else {
		voices, total, err = s.voiceRepo.List(ctx, req.ToModel())
	}

	if err != nil {
		return nil, err
	}

	// Fetch model names map
	modelConfigs, _ := s.modelConfigRepo.ListByModelType(ctx, "TTS")
	modelMap := make(map[string]string)
	if modelConfigs != nil {
		for _, mc := range modelConfigs {
			if mc.ModelName != nil {
				modelMap[mc.ID] = *mc.ModelName
			}
		}
	}

	list := make([]response.VoiceResponse, len(voices))
	for i, v := range voices {
		modelName := ""
		if v.TtsModelID != nil {
			modelName = modelMap[*v.TtsModelID]
		}
		list[i] = *s.toResponse(&v, modelName)
	}

	return &DTO.PageResult[response.VoiceResponse]{
		List: list,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	}, nil
}

func (s *voiceService) toResponse(v *manage.AiTtsVoice, modelName string) *response.VoiceResponse {
	resp := &response.VoiceResponse{
		ID:           v.ID,
		TtsModelName: modelName,
		PreviewAudio: v.PreviewAudio,
		Status:       v.Status,
	}
	if v.TtsModelID != nil {
		resp.TtsModelID = *v.TtsModelID
	}
	if v.Name != nil {
		resp.Name = *v.Name
	}
	if v.TtsVoice != nil {
		resp.TtsVoice = *v.TtsVoice
	}
	if v.Languages != nil {
		resp.Languages = *v.Languages
	}
	if v.VoiceDemo != nil {
		resp.VoiceDemo = *v.VoiceDemo
	}
	if v.Remark != nil {
		resp.Remark = *v.Remark
	}
	if v.ReferenceAudio != nil {
		resp.ReferenceAudio = *v.ReferenceAudio
	}
	if v.ReferenceText != nil {
		resp.ReferenceText = *v.ReferenceText
	}
	if v.Sort != nil {
		resp.Sort = *v.Sort
	}
	if v.CreateDate != nil {
		resp.CreateDate = *v.CreateDate
	}
	if v.UpdateDate != nil {
		resp.UpdateDate = *v.UpdateDate
	}
	return resp
}
