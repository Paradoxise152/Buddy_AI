package manage_test

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	xiaozhi2 "ASP/internal/service/xiaozhi"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAiTtsVoiceRepo
type MockAiTtsVoiceRepo struct {
	mock.Mock
}

func (m *MockAiTtsVoiceRepo) Create(ctx context.Context, voice *manage.AiTtsVoice) error {
	args := m.Called(ctx, voice)
	return args.Error(0)
}

func (m *MockAiTtsVoiceRepo) GetByID(ctx context.Context, id string) (*manage.AiTtsVoice, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*manage.AiTtsVoice), args.Error(1)
}

func (m *MockAiTtsVoiceRepo) Update(ctx context.Context, voice *manage.AiTtsVoice) error {
	args := m.Called(ctx, voice)
	return args.Error(0)
}

func (m *MockAiTtsVoiceRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockAiTtsVoiceRepo) List(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	args := m.Called(ctx, page)
	return args.Get(0).([]manage.AiTtsVoice), args.Get(1).(int64), args.Error(2)
}

func (m *MockAiTtsVoiceRepo) ListByModelID(ctx context.Context, ttsModelID string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	args := m.Called(ctx, ttsModelID, page)
	return args.Get(0).([]manage.AiTtsVoice), args.Get(1).(int64), args.Error(2)
}

func (m *MockAiTtsVoiceRepo) Search(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	args := m.Called(ctx, keyword, page)
	return args.Get(0).([]manage.AiTtsVoice), args.Get(1).(int64), args.Error(2)
}

func (m *MockAiTtsVoiceRepo) UpdateStatus(ctx context.Context, id string, status int) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockAiTtsVoiceRepo) ListEnabled(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	args := m.Called(ctx, page)
	return args.Get(0).([]manage.AiTtsVoice), args.Get(1).(int64), args.Error(2)
}

func (m *MockAiTtsVoiceRepo) SearchEnabled(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	args := m.Called(ctx, keyword, page)
	return args.Get(0).([]manage.AiTtsVoice), args.Get(1).(int64), args.Error(2)
}

// MockAiModelConfigRepo
type MockAiModelConfigRepo struct {
	mock.Mock
}

func (m *MockAiModelConfigRepo) Create(ctx context.Context, config *xiaozhi.AiModelConfig) error {
	return nil
}
func (m *MockAiModelConfigRepo) Update(ctx context.Context, config *xiaozhi.AiModelConfig) error {
	return nil
}
func (m *MockAiModelConfigRepo) Delete(ctx context.Context, id string) error {
	return nil
}
func (m *MockAiModelConfigRepo) List(ctx context.Context, page common.Page) ([]xiaozhi.AiModelConfig, int64, error) {
	return nil, 0, nil
}

func (m *MockAiModelConfigRepo) GetByID(ctx context.Context, id string) (*xiaozhi.AiModelConfig, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*xiaozhi.AiModelConfig), args.Error(1)
}

func (m *MockAiModelConfigRepo) ListByModelType(ctx context.Context, modelType string) ([]xiaozhi.AiModelConfig, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]xiaozhi.AiModelConfig), args.Error(1)
}

func TestVoiceService_Create(t *testing.T) {
	mockVoiceRepo := new(MockAiTtsVoiceRepo)
	mockConfigRepo := new(MockAiModelConfigRepo)
	svc := xiaozhi2.NewVoiceService(mockVoiceRepo, mockConfigRepo)

	// Case 1: Success
	modelType := "TTS"
	modelName := "TestModel"
	mockConfigRepo.On("GetByID", mock.Anything, "model1").Return(&xiaozhi.AiModelConfig{
		ID:        "model1",
		ModelType: &modelType,
		ModelName: &modelName,
	}, nil)

	mockVoiceRepo.On("Create", mock.Anything, mock.MatchedBy(func(v *manage.AiTtsVoice) bool {
		return *v.TtsModelID == "model1" && *v.Name == "Voice1"
	})).Return(nil)

	resp, err := svc.Create(context.Background(), request.CreateVoiceRequest{
		TtsModelID: "model1",
		Name:       "Voice1",
		TtsVoice:   "voice_code",
	})

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "Voice1", resp.Name)
	assert.Equal(t, "TestModel", resp.TtsModelName)

	// Case 2: Invalid Model Type
	otherType := "ASR"
	mockConfigRepo.On("GetByID", mock.Anything, "model2").Return(&xiaozhi.AiModelConfig{
		ID:        "model2",
		ModelType: &otherType,
	}, nil)

	_, err = svc.Create(context.Background(), request.CreateVoiceRequest{
		TtsModelID: "model2",
	})
	assert.ErrorIs(t, err, xiaozhi2.ErrInvalidModelType)
}

func TestVoiceService_Get(t *testing.T) {
	mockVoiceRepo := new(MockAiTtsVoiceRepo)
	mockConfigRepo := new(MockAiModelConfigRepo)
	svc := xiaozhi2.NewVoiceService(mockVoiceRepo, mockConfigRepo)

	id := "voice1"
	modelID := "model1"
	modelType := "TTS"
	modelName := "TestModel"
	name := "Voice1"

	mockVoiceRepo.On("GetByID", mock.Anything, id).Return(&manage.AiTtsVoice{
		AiTtsVoice: xiaozhi.AiTtsVoice{
			ID:         id,
			TtsModelID: &modelID,
			Name:       &name,
		},
	}, nil)

	mockConfigRepo.On("GetByID", mock.Anything, modelID).Return(&xiaozhi.AiModelConfig{
		ID:        modelID,
		ModelType: &modelType,
		ModelName: &modelName,
	}, nil)

	resp, err := svc.Get(context.Background(), id)
	assert.NoError(t, err)
	assert.Equal(t, name, resp.Name)
	assert.Equal(t, modelName, resp.TtsModelName)
}
