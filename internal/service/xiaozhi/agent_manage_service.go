package xiaozhi

import (
	adminDTO "ASP/internal/api/v1/DTO/admin"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"
	svcReq "ASP/internal/service/DTO/request"
	svcResp "ASP/internal/service/DTO/response"
	manage2 "ASP/internal/service/manage"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AgentManageService interface {
	CreateAgent(ctx context.Context, req svcReq.AgentCreateRequest) (*svcResp.AgentDetail, error)
	GetAgentByID(ctx context.Context, id string) (*svcResp.AgentDetail, error)
	ListAgents(ctx context.Context, page common.Page) ([]svcResp.AgentSummary, int64, error)
	SearchAgentsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.AgentSummary, int64, error)
	ListAgentsByAuditStatus(ctx context.Context, req adminDTO.ListAgentAuditRequest) ([]svcResp.AgentDetail, int64, error)
	ListAgentsByClient(ctx context.Context, clientID uint, page common.Page) ([]svcResp.AgentSummary, int64, error)
	UpdateAgent(ctx context.Context, req svcReq.AgentUpdateRequest) error
	DeleteAgent(ctx context.Context, id string) error
	ApproveAgent(ctx context.Context, id string) error
	RejectAgent(ctx context.Context, id string) error
}

type agentManageService struct {
	agentRepo  repo.AgentRepo
	clientRepo repo.ClientRepo
	voiceRepo  repo.AiTtsVoiceRepo
}

func NewAgentManageService(r repo.AgentRepo, cr repo.ClientRepo, vr repo.AiTtsVoiceRepo) AgentManageService {
	return &agentManageService{
		agentRepo:  r,
		clientRepo: cr,
		voiceRepo:  vr,
	}
}

func (s *agentManageService) CreateAgent(ctx context.Context, req svcReq.AgentCreateRequest) (*svcResp.AgentDetail, error) {
	// Generate ID
	id := strings.ReplaceAll(uuid.New().String(), "-", "")
	now := time.Now()

	aiAgent := xiaozhi.AiAgent{
		ID:              id,
		AgentCode:       &req.AgentCode,
		AgentName:       &req.AgentName,
		AsrModelID:      &req.AsrModelID,
		VadModelID:      &req.VadModelID,
		LlmModelID:      &req.LlmModelID,
		VllmModelID:     &req.VllmModelID,
		TtsModelID:      &req.TtsModelID,
		TtsVoiceID:      &req.TtsVoiceID,
		MemModelID:      &req.MemModelID,
		IntentModelID:   &req.IntentModelID,
		SystemPrompt:    &req.SystemPrompt,
		SummaryMemory:   &req.SummaryMemory,
		ChatHistoryConf: req.ChatHistoryConf,
		LangCode:        &req.LangCode,
		Language:        &req.Language,
		Sort:            &req.Sort,
		Creator:         &req.Creator,
		CreatedAt:       &now,
		Updater:         &req.Creator,
		UpdatedAt:       &now,
	}

	agentExtra := manage.AgentExtra{
		AgentID:   id,
		Extra:     req.Extra,
		AvatarURL: req.AvatarURL,
		Emotion:   req.Emotion,
	}

	agent := &manage.Agent{
		AiAgent:    aiAgent,
		AgentExtra: agentExtra,
	}

	if err := s.agentRepo.Create(ctx, agent); err != nil {
		return nil, err
	}

	return s.toDetail(agent), nil
}

func (s *agentManageService) GetAgentByID(ctx context.Context, id string) (*svcResp.AgentDetail, error) {
	if id == "" {
		return nil, manage2.ErrInvalidID
	}
	agent, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, manage2.ErrAgentNotFound
		}
		return nil, err
	}
	detail := s.toDetail(agent)
	s.enrichAgentDetail(ctx, detail, agent)
	return detail, nil
}

func (s *agentManageService) ListAgents(ctx context.Context, page common.Page) ([]svcResp.AgentSummary, int64, error) {
	agents, total, err := s.agentRepo.List(ctx, page)
	if err != nil {
		return nil, 0, err
	}
	return s.toSummaryList(agents), total, nil
}

func (s *agentManageService) SearchAgentsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.AgentSummary, int64, error) {
	if keyword == "" {
		// If keyword is empty, maybe fallback to list or return empty?
		// Usually search with empty keyword acts as list.
		return s.ListAgents(ctx, page)
	}
	agents, total, err := s.agentRepo.Search(ctx, keyword, page)
	if err != nil {
		return nil, 0, err
	}
	return s.toSummaryList(agents), total, nil
}

func (s *agentManageService) ListAgentsByAuditStatus(ctx context.Context, req adminDTO.ListAgentAuditRequest) ([]svcResp.AgentDetail, int64, error) {
	agents, total, err := s.agentRepo.ListByAuditStatus(ctx, req.AuditStatus, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	out := make([]svcResp.AgentDetail, 0, len(agents))
	for _, a := range agents {
		detail := s.toDetail(&a)
		s.enrichAgentDetail(ctx, detail, &a)
		out = append(out, *detail)
	}
	return out, total, nil
}

func (s *agentManageService) ListAgentsByClient(ctx context.Context, clientID uint, page common.Page) ([]svcResp.AgentSummary, int64, error) {
	// 1. Get Client by ID
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If client not found, we can return empty or error. Usually clearer to return error?
			// But maybe return empty list is fine?
			// Let's assume error if client id is invalid/not found for strictness.
			// But wait, manage2.ErrClientNotFound might not be imported or available easily here without circle?
			// "ASP/internal/service/manage" is imported as manage2.
			// Let's check if ErrClientNotFound exists.
			return nil, 0, err
		}
		return nil, 0, err
	}

	// 2. Use XiaozhiUserID to list agents
	agents, total, err := s.agentRepo.ListByUserID(ctx, int64(client.XiaozhiUserID), page)
	if err != nil {
		return nil, 0, err
	}

	return s.toSummaryList(agents), total, nil
}

func (s *agentManageService) UpdateAgent(ctx context.Context, req svcReq.AgentUpdateRequest) error {
	if req.ID == "" {
		return manage2.ErrInvalidID
	}
	// Fetch existing
	existing, err := s.agentRepo.GetByID(ctx, req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return manage2.ErrAgentNotFound
		}
		return err
	}

	// Update fields if provided
	if req.AgentCode != nil {
		existing.AiAgent.AgentCode = req.AgentCode
	}
	if req.AgentName != nil {
		existing.AiAgent.AgentName = req.AgentName
	}
	if req.AsrModelID != nil {
		existing.AiAgent.AsrModelID = req.AsrModelID
	}
	if req.VadModelID != nil {
		existing.AiAgent.VadModelID = req.VadModelID
	}
	if req.LlmModelID != nil {
		existing.AiAgent.LlmModelID = req.LlmModelID
	}
	if req.VllmModelID != nil {
		existing.AiAgent.VllmModelID = req.VllmModelID
	}
	if req.TtsModelID != nil {
		existing.AiAgent.TtsModelID = req.TtsModelID
	}
	if req.TtsVoiceID != nil {
		existing.AiAgent.TtsVoiceID = req.TtsVoiceID
	}
	if req.MemModelID != nil {
		existing.AiAgent.MemModelID = req.MemModelID
	}
	if req.IntentModelID != nil {
		existing.AiAgent.IntentModelID = req.IntentModelID
	}
	if req.SystemPrompt != nil {
		existing.AiAgent.SystemPrompt = req.SystemPrompt
	}
	if req.SummaryMemory != nil {
		existing.AiAgent.SummaryMemory = req.SummaryMemory
	}
	if req.ChatHistoryConf != nil {
		existing.AiAgent.ChatHistoryConf = *req.ChatHistoryConf
	}
	if req.LangCode != nil {
		existing.AiAgent.LangCode = req.LangCode
	}
	if req.Language != nil {
		existing.AiAgent.Language = req.Language
	}
	if req.Sort != nil {
		existing.AiAgent.Sort = req.Sort
	}
	if req.Extra != nil {
		existing.AgentExtra.Extra = *req.Extra
	}
	if req.Emotion != nil {
		existing.AgentExtra.Emotion = *req.Emotion
	}

	now := time.Now()
	existing.AiAgent.UpdatedAt = &now
	existing.AiAgent.Updater = &req.Updater

	return s.agentRepo.Update(ctx, existing)
}

func (s *agentManageService) DeleteAgent(ctx context.Context, id string) error {
	if id == "" {
		return manage2.ErrInvalidID
	}
	err := s.agentRepo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return manage2.ErrAgentNotFound
	}
	return err
}

func (s *agentManageService) ApproveAgent(ctx context.Context, id string) error {
	if id == "" {
		return manage2.ErrInvalidID
	}
	return s.agentRepo.UpdateAuditStatus(ctx, id, 2)
}

func (s *agentManageService) RejectAgent(ctx context.Context, id string) error {
	if id == "" {
		return manage2.ErrInvalidID
	}
	return s.agentRepo.UpdateAuditStatus(ctx, id, 3)
}

// Helpers

func (s *agentManageService) toDetail(a *manage.Agent) *svcResp.AgentDetail {
	return &svcResp.AgentDetail{
		ID:              a.AiAgent.ID,
		UserID:          a.AiAgent.UserID,
		AgentCode:       a.AiAgent.AgentCode,
		AgentName:       a.AiAgent.AgentName,
		AsrModelID:      a.AiAgent.AsrModelID,
		VadModelID:      a.AiAgent.VadModelID,
		LlmModelID:      a.AiAgent.LlmModelID,
		VllmModelID:     a.AiAgent.VllmModelID,
		TtsModelID:      a.AiAgent.TtsModelID,
		TtsVoiceID:      a.AiAgent.TtsVoiceID,
		MemModelID:      a.AiAgent.MemModelID,
		IntentModelID:   a.AiAgent.IntentModelID,
		SystemPrompt:    a.AiAgent.SystemPrompt,
		SummaryMemory:   a.AiAgent.SummaryMemory,
		ChatHistoryConf: a.AiAgent.ChatHistoryConf,
		LangCode:        a.AiAgent.LangCode,
		Language:        a.AiAgent.Language,
		Sort:            a.AiAgent.Sort,
		Creator:         a.AiAgent.Creator,
		CreatedAt:       a.AiAgent.CreatedAt,
		Updater:         a.AiAgent.Updater,
		UpdatedAt:       a.AiAgent.UpdatedAt,
		Extra:           a.AgentExtra.Extra,
		AvatarURL:       a.AgentExtra.AvatarURL,
		Emotion:         a.AgentExtra.Emotion,
		AuditStatus:     a.AgentExtra.AuditStatus,
	}
}

func (s *agentManageService) toSummaryList(agents []manage.Agent) []svcResp.AgentSummary {
	out := make([]svcResp.AgentSummary, 0, len(agents))
	for _, a := range agents {
		out = append(out, svcResp.AgentSummary{
			ID:        a.AiAgent.ID,
			AgentName: a.AiAgent.AgentName,
			AgentCode: a.AiAgent.AgentCode,
			LangCode:  a.AiAgent.LangCode,
			Language:  a.AiAgent.Language,
			AvatarURL: &a.AgentExtra.AvatarURL,
		})
	}
	return out
}

func (s *agentManageService) enrichAgentDetail(ctx context.Context, detail *svcResp.AgentDetail, agent *manage.Agent) {
	// Manufacturer Info
	if s.clientRepo != nil && agent.AiAgent.UserID != nil {
		client, err := s.clientRepo.GetByXiaozhiUserID(ctx, uint(*agent.AiAgent.UserID))
		// Log error if needed, but here we just ignore if not found to avoid breaking main flow
		if err == nil && client != nil {
			detail.Manufacturer = &svcResp.ManufacturerInfo{
				ClientID:   client.ID,
				ClientName: client.ClientUsername,
			}
		}
	}

	// Voice Info
	if s.voiceRepo != nil && agent.AiAgent.TtsVoiceID != nil && *agent.AiAgent.TtsVoiceID != "" {
		voice, err := s.voiceRepo.GetByID(ctx, *agent.AiAgent.TtsVoiceID)
		if err == nil && voice != nil {
			name := ""
			if voice.Name != nil {
				name = *voice.Name
			}
			detail.VoiceInfo = &svcResp.VoiceInfo{
				ID:   voice.ID,
				Name: name,
			}
		}
	}
}
