package repo

import (
	"ASP/internal/model/common"
	"ASP/internal/model/xiaozhi"
	"context"

	"gorm.io/gorm"
)

type AiModelConfigRepo interface {
	Create(ctx context.Context, config *xiaozhi.AiModelConfig) error
	GetByID(ctx context.Context, id string) (*xiaozhi.AiModelConfig, error)
	Update(ctx context.Context, config *xiaozhi.AiModelConfig) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, page common.Page) ([]xiaozhi.AiModelConfig, int64, error)
	ListByModelType(ctx context.Context, modelType string) ([]xiaozhi.AiModelConfig, error)
}

type aiModelConfigRepo struct {
	db *gorm.DB
}

func NewAiModelConfigRepo(db *gorm.DB) AiModelConfigRepo {
	return &aiModelConfigRepo{db: db}
}

func (r *aiModelConfigRepo) Create(ctx context.Context, config *xiaozhi.AiModelConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

func (r *aiModelConfigRepo) GetByID(ctx context.Context, id string) (*xiaozhi.AiModelConfig, error) {
	var config xiaozhi.AiModelConfig
	if err := r.db.WithContext(ctx).First(&config, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *aiModelConfigRepo) Update(ctx context.Context, config *xiaozhi.AiModelConfig) error {
	return r.db.WithContext(ctx).Model(&xiaozhi.AiModelConfig{}).Where("id = ?", config.ID).Updates(config).Error
}

func (r *aiModelConfigRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&xiaozhi.AiModelConfig{}, "id = ?", id).Error
}

func (r *aiModelConfigRepo) List(ctx context.Context, page common.Page) ([]xiaozhi.AiModelConfig, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiModelConfig{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var configs []xiaozhi.AiModelConfig
	if err := db.Scopes(page.Paginate()).Find(&configs).Error; err != nil {
		return nil, 0, err
	}
	return configs, total, nil
}

func (r *aiModelConfigRepo) ListByModelType(ctx context.Context, modelType string) ([]xiaozhi.AiModelConfig, error) {
	var configs []xiaozhi.AiModelConfig
	if err := r.db.WithContext(ctx).Model(&xiaozhi.AiModelConfig{}).Where("model_type = ?", modelType).Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}
