package repo

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"context"
	"errors"

	"gorm.io/gorm"
)

type AiTtsVoiceRepo interface {
	Create(ctx context.Context, voice *manage.AiTtsVoice) error
	GetByID(ctx context.Context, id string) (*manage.AiTtsVoice, error)
	Update(ctx context.Context, voice *manage.AiTtsVoice) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error)
	ListByModelID(ctx context.Context, ttsModelID string, page common.Page) ([]manage.AiTtsVoice, int64, error)
	Search(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error)
	UpdateStatus(ctx context.Context, id string, status int) error
	ListEnabled(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error)
	SearchEnabled(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error)
}

type aiTtsVoiceRepo struct {
	db *gorm.DB
}

func NewAiTtsVoiceRepo(db *gorm.DB) AiTtsVoiceRepo {
	return &aiTtsVoiceRepo{db: db}
}

func (r *aiTtsVoiceRepo) Create(ctx context.Context, voice *manage.AiTtsVoice) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Create Core
		if err := tx.Create(&voice.AiTtsVoice).Error; err != nil {
			return err
		}
		// 2. Create Extra
		extra := voice.TtsVoiceExtra
		extra.VoiceID = voice.ID
		if err := tx.Create(&extra).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *aiTtsVoiceRepo) GetByID(ctx context.Context, id string) (*manage.AiTtsVoice, error) {
	var core xiaozhi.AiTtsVoice
	if err := r.db.WithContext(ctx).First(&core, "id = ?", id).Error; err != nil {
		return nil, err
	}

	var extra manage.TtsVoiceExtra
	// Use Find to avoid ErrRecordNotFound if extra doesn't exist
	if err := r.db.WithContext(ctx).Where("voice_id = ?", id).First(&extra).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		// If extra not found, return with empty extra
		return &manage.AiTtsVoice{
			AiTtsVoice: core,
		}, nil
	}

	return &manage.AiTtsVoice{
		AiTtsVoice:    core,
		TtsVoiceExtra: extra,
	}, nil
}

func (r *aiTtsVoiceRepo) Update(ctx context.Context, voice *manage.AiTtsVoice) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&xiaozhi.AiTtsVoice{}).Where("id = ?", voice.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}

		// 1. Update Core
		if err := tx.Model(&voice.AiTtsVoice).Updates(&voice.AiTtsVoice).Error; err != nil {
			return err
		}

		// 2. Update Extra (Upsert)
		var extra manage.TtsVoiceExtra
		if err := tx.Where("voice_id = ?", voice.ID).First(&extra).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		extra.VoiceID = voice.ID
		extra.PreviewAudio = voice.PreviewAudio

		if err := tx.Save(&extra).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *aiTtsVoiceRepo) UpdateStatus(ctx context.Context, id string, status int) error {
	return r.db.WithContext(ctx).Model(&manage.TtsVoiceExtra{}).Where("voice_id = ?", id).Update("status", status).Error
}

func (r *aiTtsVoiceRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Delete Extra
		if err := tx.Where("voice_id = ?", id).Delete(&manage.TtsVoiceExtra{}).Error; err != nil {
			return err
		}
		// 2. Delete Core
		if err := tx.Delete(&xiaozhi.AiTtsVoice{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *aiTtsVoiceRepo) List(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiTtsVoice{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var cores []xiaozhi.AiTtsVoice
	if err := db.Scopes(page.Paginate()).Find(&cores).Error; err != nil {
		return nil, 0, err
	}

	return r.fetchExtras(ctx, cores, total)
}

func (r *aiTtsVoiceRepo) ListEnabled(ctx context.Context, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiTtsVoice{}).Where("id IN (SELECT voice_id FROM asp_tts_voice_extra WHERE status = ?)", 1)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var cores []xiaozhi.AiTtsVoice
	if err := db.Scopes(page.Paginate()).Find(&cores).Error; err != nil {
		return nil, 0, err
	}

	return r.fetchExtras(ctx, cores, total)
}

func (r *aiTtsVoiceRepo) Search(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiTtsVoice{})
	if keyword != "" {
		db = db.Where("name LIKE ? OR remark LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var cores []xiaozhi.AiTtsVoice
	if err := db.Scopes(page.Paginate()).Find(&cores).Error; err != nil {
		return nil, 0, err
	}

	return r.fetchExtras(ctx, cores, total)
}

func (r *aiTtsVoiceRepo) SearchEnabled(ctx context.Context, keyword string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiTtsVoice{}).Where("id IN (SELECT voice_id FROM asp_tts_voice_extra WHERE status = ?)", 1)
	if keyword != "" {
		db = db.Where("name LIKE ? OR remark LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var cores []xiaozhi.AiTtsVoice
	if err := db.Scopes(page.Paginate()).Find(&cores).Error; err != nil {
		return nil, 0, err
	}

	return r.fetchExtras(ctx, cores, total)
}

func (r *aiTtsVoiceRepo) ListByModelID(ctx context.Context, ttsModelID string, page common.Page) ([]manage.AiTtsVoice, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiTtsVoice{}).Where("tts_model_id = ?", ttsModelID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var cores []xiaozhi.AiTtsVoice
	if err := db.Scopes(page.Paginate()).Find(&cores).Error; err != nil {
		return nil, 0, err
	}

	return r.fetchExtras(ctx, cores, total)
}

func (r *aiTtsVoiceRepo) fetchExtras(ctx context.Context, cores []xiaozhi.AiTtsVoice, total int64) ([]manage.AiTtsVoice, int64, error) {
	if len(cores) == 0 {
		return []manage.AiTtsVoice{}, total, nil
	}

	ids := make([]string, len(cores))
	for i, c := range cores {
		ids[i] = c.ID
	}

	var extras []manage.TtsVoiceExtra
	if err := r.db.WithContext(ctx).Where("voice_id IN ?", ids).Find(&extras).Error; err != nil {
		return nil, 0, err
	}

	extraMap := make(map[string]manage.TtsVoiceExtra)
	for _, e := range extras {
		extraMap[e.VoiceID] = e
	}

	results := make([]manage.AiTtsVoice, len(cores))
	for i, c := range cores {
		results[i] = manage.AiTtsVoice{
			AiTtsVoice:    c,
			TtsVoiceExtra: extraMap[c.ID],
		}
	}
	return results, total, nil
}
