package manage_test

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	svcReq "ASP/internal/service/DTO/request"
	svc "ASP/internal/service/manage"
	xiaozhi2 "ASP/internal/service/xiaozhi"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockAgentRepo implements repo.AgentRepo
type MockAgentRepo struct {
	mock.Mock
}

func (m *MockAgentRepo) Create(ctx context.Context, agent *manage.Agent) error {
	args := m.Called(ctx, agent)
	return args.Error(0)
}

func (m *MockAgentRepo) GetByID(ctx context.Context, id string) (*manage.Agent, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*manage.Agent), args.Error(1)
}

func (m *MockAgentRepo) List(ctx context.Context, page common.Page) ([]manage.Agent, int64, error) {
	args := m.Called(ctx, page)
	return args.Get(0).([]manage.Agent), args.Get(1).(int64), args.Error(2)
}

func (m *MockAgentRepo) ListByUserID(ctx context.Context, userID int64, page common.Page) ([]manage.Agent, int64, error) {
	args := m.Called(ctx, userID, page)
	return args.Get(0).([]manage.Agent), args.Get(1).(int64), args.Error(2)
}

func (m *MockAgentRepo) Search(ctx context.Context, name string, page common.Page) ([]manage.Agent, int64, error) {
	args := m.Called(ctx, name, page)
	return args.Get(0).([]manage.Agent), args.Get(1).(int64), args.Error(2)
}

func (m *MockAgentRepo) SearchByUserID(ctx context.Context, userID int64, name string, page common.Page) ([]manage.Agent, int64, error) {
	args := m.Called(ctx, userID, name, page)
	return args.Get(0).([]manage.Agent), args.Get(1).(int64), args.Error(2)
}

func (m *MockAgentRepo) ListByAuditStatus(ctx context.Context, status *int, name string, page common.Page) ([]manage.Agent, int64, error) {
	args := m.Called(ctx, status, name, page)
	return args.Get(0).([]manage.Agent), args.Get(1).(int64), args.Error(2)
}

func (m *MockAgentRepo) UpdateAuditStatus(ctx context.Context, id string, status int) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockAgentRepo) Update(ctx context.Context, agent *manage.Agent) error {
	args := m.Called(ctx, agent)
	return args.Error(0)
}

func (m *MockAgentRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestAgentManageService_CreateAgent(t *testing.T) {
	t.Run("Success_AllFields", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()

		req := svcReq.AgentCreateRequest{
			AgentCode:       "code",
			AgentName:       "name",
			AsrModelID:      "asr",
			VadModelID:      "vad",
			LlmModelID:      "llm",
			VllmModelID:     "vllm",
			TtsModelID:      "tts",
			TtsVoiceID:      "voice",
			MemModelID:      "mem",
			IntentModelID:   "intent",
			SystemPrompt:    "sys",
			SummaryMemory:   "sum",
			ChatHistoryConf: 1,
			LangCode:        "zh-CN",
			Language:        "zh",
			Sort:            10,
			Extra:           "extra",
			Creator:         999,
		}

		mockRepo.On("Create", ctx, mock.MatchedBy(func(a *manage.Agent) bool {
			return *a.AiAgent.AgentCode == req.AgentCode &&
				*a.AiAgent.AgentName == req.AgentName &&
				*a.AiAgent.AsrModelID == req.AsrModelID &&
				*a.AiAgent.VadModelID == req.VadModelID &&
				*a.AiAgent.LlmModelID == req.LlmModelID &&
				*a.AiAgent.VllmModelID == req.VllmModelID &&
				*a.AiAgent.TtsModelID == req.TtsModelID &&
				*a.AiAgent.TtsVoiceID == req.TtsVoiceID &&
				*a.AiAgent.MemModelID == req.MemModelID &&
				*a.AiAgent.IntentModelID == req.IntentModelID &&
				*a.AiAgent.SystemPrompt == req.SystemPrompt &&
				*a.AiAgent.SummaryMemory == req.SummaryMemory &&
				a.AiAgent.ChatHistoryConf == req.ChatHistoryConf &&
				*a.AiAgent.LangCode == req.LangCode &&
				*a.AiAgent.Language == req.Language &&
				*a.AiAgent.Sort == req.Sort &&
				a.AgentExtra.Extra == req.Extra &&
				*a.AiAgent.Creator == req.Creator
		})).Return(nil)

		detail, err := service.CreateAgent(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, detail)

		// Verify toDetail mapping
		assert.NotEmpty(t, detail.ID)
		assert.Equal(t, req.AgentCode, *detail.AgentCode)
		assert.Equal(t, req.AgentName, *detail.AgentName)
		assert.Equal(t, req.AsrModelID, *detail.AsrModelID)
		assert.Equal(t, req.VadModelID, *detail.VadModelID)
		assert.Equal(t, req.LlmModelID, *detail.LlmModelID)
		assert.Equal(t, req.VllmModelID, *detail.VllmModelID)
		assert.Equal(t, req.TtsModelID, *detail.TtsModelID)
		assert.Equal(t, req.TtsVoiceID, *detail.TtsVoiceID)
		assert.Equal(t, req.MemModelID, *detail.MemModelID)
		assert.Equal(t, req.IntentModelID, *detail.IntentModelID)
		assert.Equal(t, req.SystemPrompt, *detail.SystemPrompt)
		assert.Equal(t, req.SummaryMemory, *detail.SummaryMemory)
		assert.Equal(t, req.ChatHistoryConf, detail.ChatHistoryConf)
		assert.Equal(t, req.LangCode, *detail.LangCode)
		assert.Equal(t, req.Language, *detail.Language)
		assert.Equal(t, req.Sort, *detail.Sort)
		assert.Equal(t, req.Extra, detail.Extra)
		assert.Equal(t, req.Creator, *detail.Creator)

		mockRepo.AssertExpectations(t)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()

		req := svcReq.AgentCreateRequest{}
		expectedErr := errors.New("db error")

		mockRepo.On("Create", ctx, mock.Anything).Return(expectedErr)

		detail, err := service.CreateAgent(ctx, req)
		assert.ErrorIs(t, err, expectedErr)
		assert.Nil(t, detail)

		mockRepo.AssertExpectations(t)
	})
}

func TestAgentManageService_GetAgentByID(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "aid1"

		name := "test-agent"
		code := "code1"
		extra := "extra-info"

		agent := &manage.Agent{
			AiAgent: xiaozhi.AiAgent{
				ID:        id,
				AgentName: &name,
				AgentCode: &code,
			},
			AgentExtra: manage.AgentExtra{
				Extra: extra,
			},
		}

		mockRepo.On("GetByID", ctx, id).Return(agent, nil)

		detail, err := service.GetAgentByID(ctx, id)
		assert.NoError(t, err)
		assert.NotNil(t, detail)
		assert.Equal(t, id, detail.ID)
		assert.Equal(t, name, *detail.AgentName)
		assert.Equal(t, code, *detail.AgentCode)
		assert.Equal(t, extra, detail.Extra)

		mockRepo.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()

		detail, err := service.GetAgentByID(ctx, "")
		assert.ErrorIs(t, err, svc.ErrInvalidID)
		assert.Nil(t, detail)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "missing"

		mockRepo.On("GetByID", ctx, id).Return(nil, gorm.ErrRecordNotFound)

		detail, err := service.GetAgentByID(ctx, id)
		assert.ErrorIs(t, err, svc.ErrAgentNotFound)
		assert.Nil(t, detail)

		mockRepo.AssertExpectations(t)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "err"
		dbErr := errors.New("db fail")

		mockRepo.On("GetByID", ctx, id).Return(nil, dbErr)

		detail, err := service.GetAgentByID(ctx, id)
		assert.ErrorIs(t, err, dbErr)
		assert.Nil(t, detail)

		mockRepo.AssertExpectations(t)
	})
}

func TestAgentManageService_ListAgents(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		page := common.Page{Page: 1, PageSize: 10}

		name1 := "a1"
		code1 := "c1"
		lang1 := "zh"
		langCode1 := "zh-CN"

		name2 := "a2"

		agents := []manage.Agent{
			{AiAgent: xiaozhi.AiAgent{
				ID:        "1",
				AgentName: &name1,
				AgentCode: &code1,
				Language:  &lang1,
				LangCode:  &langCode1,
			}},
			{AiAgent: xiaozhi.AiAgent{ID: "2", AgentName: &name2}},
		}

		mockRepo.On("List", ctx, page).Return(agents, int64(2), nil)

		list, total, err := service.ListAgents(ctx, page)
		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, list, 2)

		// Check first item detailed mapping
		assert.Equal(t, "1", list[0].ID)
		assert.Equal(t, name1, *list[0].AgentName)
		assert.Equal(t, code1, *list[0].AgentCode)
		assert.Equal(t, lang1, *list[0].Language)
		assert.Equal(t, langCode1, *list[0].LangCode)

		assert.Equal(t, "2", list[1].ID)

		mockRepo.AssertExpectations(t)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		page := common.Page{Page: 1, PageSize: 10}

		mockRepo.On("List", ctx, page).Return([]manage.Agent{}, int64(0), errors.New("fail"))

		list, total, err := service.ListAgents(ctx, page)
		assert.Error(t, err)
		assert.Equal(t, int64(0), total)
		assert.Nil(t, list)

		mockRepo.AssertExpectations(t)
	})
}

func TestAgentManageService_SearchAgentsByName(t *testing.T) {
	t.Run("EmptyKeyword", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		page := common.Page{Page: 1, PageSize: 10}

		// Expect fallback to List
		mockRepo.On("List", ctx, page).Return([]manage.Agent{}, int64(0), nil)

		_, _, err := service.SearchAgentsByName(ctx, "", page)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("WithKeyword", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		page := common.Page{Page: 1, PageSize: 10}
		keyword := "test"

		mockRepo.On("Search", ctx, keyword, page).Return([]manage.Agent{}, int64(0), nil)

		_, _, err := service.SearchAgentsByName(ctx, keyword, page)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		page := common.Page{Page: 1, PageSize: 10}
		keyword := "test"

		mockRepo.On("Search", ctx, keyword, page).Return([]manage.Agent{}, int64(0), errors.New("fail"))

		_, _, err := service.SearchAgentsByName(ctx, keyword, page)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAgentManageService_UpdateAgent(t *testing.T) {
	t.Run("Success_AllFields", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "aid1"

		// Prepare all fields
		code := "code"
		name := "name"
		asr := "asr"
		vad := "vad"
		llm := "llm"
		vllm := "vllm"
		tts := "tts"
		voice := "voice"
		mem := "mem"
		intent := "intent"
		sys := "sys"
		sum := "sum"
		hist := 1
		langC := "zh-CN"
		lang := "zh"
		sort := uint(10)
		extra := "extra"
		updater := int64(999)

		req := svcReq.AgentUpdateRequest{
			ID:              id,
			AgentCode:       &code,
			AgentName:       &name,
			AsrModelID:      &asr,
			VadModelID:      &vad,
			LlmModelID:      &llm,
			VllmModelID:     &vllm,
			TtsModelID:      &tts,
			TtsVoiceID:      &voice,
			MemModelID:      &mem,
			IntentModelID:   &intent,
			SystemPrompt:    &sys,
			SummaryMemory:   &sum,
			ChatHistoryConf: &hist,
			LangCode:        &langC,
			Language:        &lang,
			Sort:            &sort,
			Extra:           &extra,
			Updater:         updater,
		}

		oldAgent := &manage.Agent{
			AiAgent:    xiaozhi.AiAgent{ID: id},
			AgentExtra: manage.AgentExtra{},
		}

		mockRepo.On("GetByID", ctx, id).Return(oldAgent, nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(a *manage.Agent) bool {
			return *a.AiAgent.AgentCode == code &&
				*a.AiAgent.AgentName == name &&
				*a.AiAgent.AsrModelID == asr &&
				*a.AiAgent.VadModelID == vad &&
				*a.AiAgent.LlmModelID == llm &&
				*a.AiAgent.VllmModelID == vllm &&
				*a.AiAgent.TtsModelID == tts &&
				*a.AiAgent.TtsVoiceID == voice &&
				*a.AiAgent.MemModelID == mem &&
				*a.AiAgent.IntentModelID == intent &&
				*a.AiAgent.SystemPrompt == sys &&
				*a.AiAgent.SummaryMemory == sum &&
				a.AiAgent.ChatHistoryConf == hist &&
				*a.AiAgent.LangCode == langC &&
				*a.AiAgent.Language == lang &&
				*a.AiAgent.Sort == sort &&
				a.AgentExtra.Extra == extra &&
				*a.AiAgent.Updater == updater &&
				a.AiAgent.UpdatedAt != nil
		})).Return(nil)

		err := service.UpdateAgent(ctx, req)
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Success_Partial", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "aid1"
		newName := "updated"

		req := svcReq.AgentUpdateRequest{
			ID:        id,
			AgentName: &newName,
			Updater:   123,
		}

		oldAgent := &manage.Agent{
			AiAgent:    xiaozhi.AiAgent{ID: id, AgentName: new(string)},
			AgentExtra: manage.AgentExtra{},
		}

		mockRepo.On("GetByID", ctx, id).Return(oldAgent, nil)
		mockRepo.On("Update", ctx, mock.MatchedBy(func(a *manage.Agent) bool {
			// Should verify that only name updated and other fields remained same (if they were set)
			// Here oldAgent was empty, so others are zero values.
			return *a.AiAgent.AgentName == newName
		})).Return(nil)

		err := service.UpdateAgent(ctx, req)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		req := svcReq.AgentUpdateRequest{ID: ""}

		err := service.UpdateAgent(ctx, req)
		assert.ErrorIs(t, err, svc.ErrInvalidID)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "missing"
		req := svcReq.AgentUpdateRequest{ID: id}

		mockRepo.On("GetByID", ctx, id).Return(nil, gorm.ErrRecordNotFound)

		err := service.UpdateAgent(ctx, req)
		assert.ErrorIs(t, err, svc.ErrAgentNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("GetError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "err"
		req := svcReq.AgentUpdateRequest{ID: id}

		mockRepo.On("GetByID", ctx, id).Return(nil, errors.New("get fail"))

		err := service.UpdateAgent(ctx, req)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAgentManageService_DeleteAgent(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "aid1"

		mockRepo.On("Delete", ctx, id).Return(nil)

		err := service.DeleteAgent(ctx, id)
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()

		err := service.DeleteAgent(ctx, "")
		assert.ErrorIs(t, err, svc.ErrInvalidID)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "missing"

		mockRepo.On("Delete", ctx, id).Return(gorm.ErrRecordNotFound)

		err := service.DeleteAgent(ctx, id)
		assert.ErrorIs(t, err, svc.ErrAgentNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockAgentRepo)
		service := xiaozhi2.NewAgentManageService(mockRepo, nil, nil)
		ctx := context.Background()
		id := "err"

		mockRepo.On("Delete", ctx, id).Return(errors.New("del fail"))

		err := service.DeleteAgent(ctx, id)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}
