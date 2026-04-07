package admin

import (
	DTO "ASP/internal/api/v1/DTO/admin"
	commonDTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"
	"context"
	"strings"

	"github.com/google/uuid"
)

type AgentTemplateService interface {
	Create(ctx context.Context, req DTO.AgentTemplateCreateReq) (*DTO.AgentTemplateResp, error)
	Update(ctx context.Context, id string, req DTO.AgentTemplateUpdateReq) error
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, id string) (*DTO.AgentTemplateResp, error)
	List(ctx context.Context, req commonDTO.SearchRequest) ([]DTO.AgentTemplateResp, int64, error)
}

type agentTemplateService struct {
	repo repo.AgentTemplateRepo
}

func NewAgentTemplateService(repo repo.AgentTemplateRepo) AgentTemplateService {
	return &agentTemplateService{repo: repo}
}

func (s *agentTemplateService) Create(ctx context.Context, req DTO.AgentTemplateCreateReq) (*DTO.AgentTemplateResp, error) {
	template := &manage.AiAgentTemplate{
		AiAgentTemplate: xiaozhi.AiAgentTemplate{
			ID:              strings.ReplaceAll(uuid.New().String(), "-", ""),
			AgentCode:       req.AgentCode,
			AgentName:       req.AgentName,
			AsrModelID:      req.AsrModelID,
			VadModelID:      req.VadModelID,
			LlmModelID:      req.LlmModelID,
			VllmModelID:     req.VllmModelID,
			TtsModelID:      req.TtsModelID,
			TtsVoiceID:      req.TtsVoiceID,
			MemModelID:      req.MemModelID,
			IntentModelID:   req.IntentModelID,
			SystemPrompt:    req.SystemPrompt,
			SummaryMemory:   req.SummaryMemory,
			ChatHistoryConf: req.ChatHistoryConf,
			LangCode:        req.LangCode,
			Language:        req.Language,
			Sort:            req.Sort,
		},
		AgentTemplateExtra: manage.AgentTemplateExtra{
			Description: req.Description,
		},
	}
	if err := s.repo.Create(ctx, template); err != nil {
		return nil, err
	}
	return s.toDTO(template), nil
}

func (s *agentTemplateService) Update(ctx context.Context, id string, req DTO.AgentTemplateUpdateReq) error {
	template := &manage.AiAgentTemplate{
		AiAgentTemplate: xiaozhi.AiAgentTemplate{
			ID:              id,
			AgentCode:       req.AgentCode,
			AgentName:       req.AgentName,
			AsrModelID:      req.AsrModelID,
			VadModelID:      req.VadModelID,
			LlmModelID:      req.LlmModelID,
			VllmModelID:     req.VllmModelID,
			TtsModelID:      req.TtsModelID,
			TtsVoiceID:      req.TtsVoiceID,
			MemModelID:      req.MemModelID,
			IntentModelID:   req.IntentModelID,
			SystemPrompt:    req.SystemPrompt,
			SummaryMemory:   req.SummaryMemory,
			ChatHistoryConf: req.ChatHistoryConf,
			LangCode:        req.LangCode,
			Language:        req.Language,
			Sort:            req.Sort,
		},
		AgentTemplateExtra: manage.AgentTemplateExtra{
			Description: req.Description,
		},
	}
	return s.repo.Update(ctx, template)
}

func (s *agentTemplateService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *agentTemplateService) Get(ctx context.Context, id string) (*DTO.AgentTemplateResp, error) {
	template, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrTemplateNotFound
	}
	return s.toDTO(template), nil
}

func (s *agentTemplateService) List(ctx context.Context, req commonDTO.SearchRequest) ([]DTO.AgentTemplateResp, int64, error) {
	templates, total, err := s.repo.Search(ctx, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	list := make([]DTO.AgentTemplateResp, len(templates))
	for i, t := range templates {
		list[i] = *s.toDTO(&t)
	}
	return list, total, nil
}

func (s *agentTemplateService) toDTO(t *manage.AiAgentTemplate) *DTO.AgentTemplateResp {
	return &DTO.AgentTemplateResp{
		ID:              t.ID,
		AgentCode:       t.AgentCode,
		AgentName:       t.AgentName,
		AsrModelID:      t.AsrModelID,
		VadModelID:      t.VadModelID,
		LlmModelID:      t.LlmModelID,
		VllmModelID:     t.VllmModelID,
		TtsModelID:      t.TtsModelID,
		TtsVoiceID:      t.TtsVoiceID,
		MemModelID:      t.MemModelID,
		IntentModelID:   t.IntentModelID,
		SystemPrompt:    t.SystemPrompt,
		SummaryMemory:   t.SummaryMemory,
		ChatHistoryConf: t.ChatHistoryConf,
		LangCode:        t.LangCode,
		Language:        t.Language,
		Sort:            t.Sort,
		Creator:         t.Creator,
		CreatedAt:       t.CreatedAt,
		Updater:         t.Updater,
		UpdatedAt:       t.UpdatedAt,
		Description:     t.Description,
	}
}
