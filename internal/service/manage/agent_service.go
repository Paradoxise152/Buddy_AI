package manage

import (
	"context"
	"errors"
	"strings"
	"time"

	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"

	"github.com/google/uuid"
)

type ClientAgentService interface {
	List(ctx context.Context, clientID uint, req DTO.SearchRequest) ([]response.ClientAgentDetail, int64, error)
	Create(ctx context.Context, clientID uint, req request.ClientAgentCreateRequest) (*response.ClientAgentDetail, error)
	Update(ctx context.Context, clientID uint, id string, req request.ClientAgentUpdateRequest) error
	Delete(ctx context.Context, clientID uint, id string) error
}

type clientAgentService struct {
	agentRepo  repo.AgentRepo
	clientRepo repo.ClientRepo
	voiceRepo  repo.AiTtsVoiceRepo
}

func NewClientAgentService(agentRepo repo.AgentRepo, clientRepo repo.ClientRepo, voiceRepo repo.AiTtsVoiceRepo) ClientAgentService {
	return &clientAgentService{
		agentRepo:  agentRepo,
		clientRepo: clientRepo,
		voiceRepo:  voiceRepo,
	}
}

func (s *clientAgentService) getXiaozhiUserID(ctx context.Context, clientID uint) (int64, error) {
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return 0, err
	}
	if client.XiaozhiUserID == 0 {
		return 0, errors.New("client not synced with xiaozhi user")
	}
	return int64(client.XiaozhiUserID), nil
}

func (s *clientAgentService) List(ctx context.Context, clientID uint, req DTO.SearchRequest) ([]response.ClientAgentDetail, int64, error) {
	uid, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return nil, 0, err
	}

	var agents []manage.Agent
	var total int64

	if req.Q != "" {
		agents, total, err = s.agentRepo.SearchByUserID(ctx, uid, req.Q, req.ToModel())
	} else {
		agents, total, err = s.agentRepo.ListByUserID(ctx, uid, req.ToModel())
	}
	if err != nil {
		return nil, 0, err
	}

	list := make([]response.ClientAgentDetail, 0, len(agents))
	for _, a := range agents {
		list = append(list, response.ClientAgentDetail{
			ID:           a.AiAgent.ID,
			AgentName:    a.AiAgent.AgentName,
			SystemPrompt: a.AiAgent.SystemPrompt,
			TtsVoiceID:   a.AiAgent.TtsVoiceID,
			AvatarURL:    &a.AgentExtra.AvatarURL,
			Emotion:      &a.AgentExtra.Emotion,
			CreatedAt:    a.AiAgent.CreatedAt,
			UpdatedAt:    a.AiAgent.UpdatedAt,
			AuditStatus:  a.AgentExtra.AuditStatus,
		})
	}
	return list, total, nil
}

func (s *clientAgentService) Create(ctx context.Context, clientID uint, req request.ClientAgentCreateRequest) (*response.ClientAgentDetail, error) {
	uid, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	// Generate a 32-character ID without hyphens
	agentID := strings.ReplaceAll(uuid.New().String(), "-", "")
	now := time.Now()
	// Using temporary variables for pointers
	name := req.AgentName
	prompt := req.SystemPrompt
	voiceID := req.TtsVoiceID
	avatarURL := req.AvatarURL
	emotion := req.Emotion

	if voiceID != "" {
		_, err := s.voiceRepo.GetByID(ctx, voiceID)
		if err != nil {
			return nil, errors.New("invalid tts_voice_id: voice not found")
		}
	}

	// Default values
	defaultChatHistoryConf := 0

	agent := &manage.Agent{
		AiAgent: xiaozhi.AiAgent{
			ID:              agentID,
			UserID:          &uid,
			AgentName:       &name,
			SystemPrompt:    &prompt,
			TtsVoiceID:      &voiceID,
			Creator:         &uid,
			CreatedAt:       &now,
			UpdatedAt:       &now,
			ChatHistoryConf: defaultChatHistoryConf,
		},
		AgentExtra: manage.AgentExtra{
			AgentID:   agentID,
			AvatarURL: avatarURL,
			Emotion:   emotion,
		},
	}

	if err := s.agentRepo.Create(ctx, agent); err != nil {
		return nil, err
	}

	return &response.ClientAgentDetail{
		ID:           agentID,
		AgentName:    &name,
		SystemPrompt: &prompt,
		TtsVoiceID:   &voiceID,
		AvatarURL:    &avatarURL,
		Emotion:      &emotion,
		CreatedAt:    &now,
		UpdatedAt:    &now,
		AuditStatus:  1, // Default pending
	}, nil
}

func (s *clientAgentService) Update(ctx context.Context, clientID uint, id string, req request.ClientAgentUpdateRequest) error {
	uid, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}

	existing, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.AiAgent.UserID == nil || *existing.AiAgent.UserID != uid {
		return errors.New("agent not found or permission denied")
	}

	if req.AgentName != "" {
		existing.AiAgent.AgentName = &req.AgentName
	}
	if req.SystemPrompt != "" {
		existing.AiAgent.SystemPrompt = &req.SystemPrompt
	}
	if req.TtsVoiceID != "" {
		_, err := s.voiceRepo.GetByID(ctx, req.TtsVoiceID)
		if err != nil {
			return errors.New("invalid tts_voice_id: voice not found")
		}
		existing.AiAgent.TtsVoiceID = &req.TtsVoiceID
	}
	if req.AvatarURL != "" {
		existing.AvatarURL = req.AvatarURL
	}
	if req.Emotion != "" {
		existing.Emotion = req.Emotion
	}
	now := time.Now()
	existing.AiAgent.UpdatedAt = &now
	existing.AiAgent.Updater = &uid

	return s.agentRepo.Update(ctx, existing)
}

func (s *clientAgentService) Delete(ctx context.Context, clientID uint, id string) error {
	uid, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}

	existing, err := s.agentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.AiAgent.UserID == nil || *existing.AiAgent.UserID != uid {
		return errors.New("agent not found or permission denied")
	}

	return s.agentRepo.Delete(ctx, id)
}
