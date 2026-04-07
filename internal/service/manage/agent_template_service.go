package manage

import (
	commonDTO "ASP/internal/api/v1/DTO/common"
	DTO "ASP/internal/api/v1/DTO/manage"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	"context"
)

type AgentTemplateService interface {
	Get(ctx context.Context, id string) (*DTO.AgentTemplateResp, error)
	List(ctx context.Context, req commonDTO.SearchRequest) ([]DTO.AgentTemplateResp, int64, error)
}

type agentTemplateService struct {
	repo repo.AgentTemplateRepo
}

func NewAgentTemplateService(repo repo.AgentTemplateRepo) AgentTemplateService {
	return &agentTemplateService{repo: repo}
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
