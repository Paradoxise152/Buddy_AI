package manage

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	"context"
	"errors"

	"gorm.io/gorm"
)

type ClientVoiceService interface {
	List(ctx context.Context, req request.ClientVoiceListRequest) (*DTO.PageResult[response.VoiceResponse], error)
	Detail(ctx context.Context, id string) (*response.VoiceResponse, error)
	Search(ctx context.Context, req request.ClientVoiceSearchRequest) (*DTO.PageResult[response.VoiceResponse], error)
}

type clientVoiceService struct {
	voiceRepo repo.AiTtsVoiceRepo
}

func NewClientVoiceService(voiceRepo repo.AiTtsVoiceRepo) ClientVoiceService {
	return &clientVoiceService{voiceRepo: voiceRepo}
}

func (s *clientVoiceService) List(ctx context.Context, req request.ClientVoiceListRequest) (*DTO.PageResult[response.VoiceResponse], error) {
	var voices []manage.AiTtsVoice
	var total int64
	var err error

	voices, total, err = s.voiceRepo.ListEnabled(ctx, req.PaginationRequest.ToModel())

	if err != nil {
		return nil, ErrDatabaseError
	}

	return s.buildPageResult(voices, total, req.Page, req.PageSize), nil
}

func (s *clientVoiceService) Detail(ctx context.Context, id string) (*response.VoiceResponse, error) {
	voice, err := s.voiceRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVoiceNotFound
		}
		return nil, ErrDatabaseError
	}

	if voice.Status != 1 {
		return nil, ErrVoiceNotFound
	}

	return s.toResponse(voice), nil
}

func (s *clientVoiceService) Search(ctx context.Context, req request.ClientVoiceSearchRequest) (*DTO.PageResult[response.VoiceResponse], error) {
	voices, total, err := s.voiceRepo.SearchEnabled(ctx, req.Q, req.PaginationRequest.ToModel())
	if err != nil {
		return nil, ErrDatabaseError
	}

	return s.buildPageResult(voices, total, req.Page, req.PageSize), nil
}

func (s *clientVoiceService) buildPageResult(voices []manage.AiTtsVoice, total int64, page, pageSize int) *DTO.PageResult[response.VoiceResponse] {
	list := make([]response.VoiceResponse, 0, len(voices))
	for _, v := range voices {
		list = append(list, *s.toResponse(&v))
	}

	return &DTO.PageResult[response.VoiceResponse]{
		List: list,
		Meta: DTO.PaginationMeta{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}
}

func (s *clientVoiceService) toResponse(v *manage.AiTtsVoice) *response.VoiceResponse {
	resp := &response.VoiceResponse{
		ID:           v.ID,
		Name:         "",
		TtsVoice:     "",
		Languages:    "",
		VoiceDemo:    "",
		PreviewAudio: v.PreviewAudio,
		Remark:       "",
		Sort:         0,
	}

	if v.CreateDate != nil {
		resp.CreateDate = *v.CreateDate
	}
	if v.UpdateDate != nil {
		resp.UpdateDate = *v.UpdateDate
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

	return resp
}
