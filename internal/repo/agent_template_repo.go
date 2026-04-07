package repo

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"context"
	"errors"

	"gorm.io/gorm"
)

type AgentTemplateRepo interface {
	Create(ctx context.Context, template *manage.AiAgentTemplate) error
	Update(ctx context.Context, template *manage.AiAgentTemplate) error
	Delete(ctx context.Context, id string) error
	GetByID(ctx context.Context, id string) (*manage.AiAgentTemplate, error)
	Search(ctx context.Context, query string, page common.Page) ([]manage.AiAgentTemplate, int64, error)
}

type agentTemplateRepo struct {
	db *gorm.DB
}

func NewAgentTemplateRepo(db *gorm.DB) AgentTemplateRepo {
	return &agentTemplateRepo{db: db}
}

func (r *agentTemplateRepo) Create(ctx context.Context, template *manage.AiAgentTemplate) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 检查 ID 是否存在
		if template.ID != "" {
			var count int64
			if err := tx.Model(&xiaozhi.AiAgentTemplate{}).Where("id = ?", template.ID).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return gorm.ErrDuplicatedKey
			}
		}

		// 1. 插入核心表
		if err := tx.Create(&template.AiAgentTemplate).Error; err != nil {
			return err
		}

		// 2. 插入扩展表
		extra := template.AgentTemplateExtra
		extra.TemplateID = template.ID
		if err := tx.Create(&extra).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *agentTemplateRepo) Update(ctx context.Context, template *manage.AiAgentTemplate) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&xiaozhi.AiAgentTemplate{}).Where("id = ?", template.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}

		// 1. 更新核心表
		if err := tx.Model(&template.AiAgentTemplate).Updates(&template.AiAgentTemplate).Error; err != nil {
			return err
		}

		// 2. 更新扩展表 (Upsert)
		var extra manage.AgentTemplateExtra
		// 查找也就是为了获取主键 ID，如果存在
		if err := tx.Where("template_id = ?", template.ID).First(&extra).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		extra.TemplateID = template.ID
		extra.Description = template.Description

		// 如果 extra.ID != 0，Save 会更新。如果 == 0，Save 会创建。
		if err := tx.Save(&extra).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *agentTemplateRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&xiaozhi.AiAgentTemplate{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}

		// 1. 删除扩展表 （先删字表）
		if err := tx.Where("template_id = ?", id).Delete(&manage.AgentTemplateExtra{}).Error; err != nil {
			return err
		}

		// 2. 删除核心表
		if err := tx.Delete(&xiaozhi.AiAgentTemplate{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *agentTemplateRepo) GetByID(ctx context.Context, id string) (*manage.AiAgentTemplate, error) {
	var indexTemplate xiaozhi.AiAgentTemplate
	if err := r.db.WithContext(ctx).First(&indexTemplate, "id = ?", id).Error; err != nil {
		return nil, err
	}

	var extra manage.AgentTemplateExtra
	// 使用 First 查找，如果没有找到不应该报错（或者是空），但 GORM First 会报错 ErrRecordNotFound
	// 我们可以使用 Find 来避免 error，或者忽略 ErrRecordNotFound
	if err := r.db.WithContext(ctx).Where("template_id = ?", id).First(&extra).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		// 如果没找到 extra，只返回 core info
		return &manage.AiAgentTemplate{
			AiAgentTemplate: indexTemplate,
		}, nil
	}

	return &manage.AiAgentTemplate{
		AiAgentTemplate:    indexTemplate,
		AgentTemplateExtra: extra,
	}, nil
}

func (r *agentTemplateRepo) Search(ctx context.Context, query string, page common.Page) ([]manage.AiAgentTemplate, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgentTemplate{})
	if query != "" {
		db = db.Where("agent_name LIKE ? OR agent_code LIKE ?", "%"+query+"%", "%"+query+"%")
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取列表
	var coreTemplates []xiaozhi.AiAgentTemplate
	if err := db.Scopes(page.Paginate()).Find(&coreTemplates).Error; err != nil {
		return nil, 0, err
	}

	// 批量获取 Extras
	if len(coreTemplates) == 0 {
		return []manage.AiAgentTemplate{}, total, nil
	}

	ids := make([]string, len(coreTemplates))
	for i, t := range coreTemplates {
		ids[i] = t.ID
	}

	var extras []manage.AgentTemplateExtra
	if err := r.db.WithContext(ctx).Where("template_id IN ?", ids).Find(&extras).Error; err != nil {
		return nil, 0, err
	}

	extraMap := make(map[string]manage.AgentTemplateExtra)
	for _, e := range extras {
		extraMap[e.TemplateID] = e
	}

	results := make([]manage.AiAgentTemplate, len(coreTemplates))
	for i, t := range coreTemplates {
		results[i] = manage.AiAgentTemplate{
			AiAgentTemplate:    t,
			AgentTemplateExtra: extraMap[t.ID],
		}
	}

	return results, total, nil
}
