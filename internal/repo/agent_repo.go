package repo

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"context"

	"gorm.io/gorm"
)

type AgentRepo interface {
	Create(ctx context.Context, agent *manage.Agent) error
	GetByID(ctx context.Context, id string) (*manage.Agent, error)
	List(ctx context.Context, page common.Page) ([]manage.Agent, int64, error)
	ListByUserID(ctx context.Context, userID int64, page common.Page) ([]manage.Agent, int64, error)
	Search(ctx context.Context, name string, page common.Page) ([]manage.Agent, int64, error)
	SearchByUserID(ctx context.Context, userID int64, name string, page common.Page) ([]manage.Agent, int64, error)
	ListByAuditStatus(ctx context.Context, status *int, name string, page common.Page) ([]manage.Agent, int64, error)
	UpdateAuditStatus(ctx context.Context, id string, status int) error
	Update(ctx context.Context, agent *manage.Agent) error
	Delete(ctx context.Context, id string) error
}

type agentRepo struct {
	db *gorm.DB
}

func NewAgentRepo(db *gorm.DB) AgentRepo {
	return &agentRepo{db: db}
}

func (r *agentRepo) Create(ctx context.Context, agent *manage.Agent) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	ai := agent.AiAgent
	if err := tx.Create(&ai).Error; err != nil {
		tx.Rollback()
		return err
	}
	extra := agent.AgentExtra
	extra.AgentID = ai.ID
	if err := tx.Create(&extra).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (r *agentRepo) GetByID(ctx context.Context, id string) (*manage.Agent, error) {
	var ai xiaozhi.AiAgent
	if err := r.db.WithContext(ctx).First(&ai, "id = ?", id).Error; err != nil {
		return nil, err
	}
	var extra manage.AgentExtra
	_ = r.db.WithContext(ctx).Where("agent_id = ?", id).First(&extra).Error
	res := &manage.Agent{
		AiAgent:    ai,
		AgentExtra: extra,
	}
	return res, nil
}

func (r *agentRepo) List(ctx context.Context, page common.Page) ([]manage.Agent, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var agents []xiaozhi.AiAgent
	if err := db.Scopes(page.Paginate()).Find(&agents).Error; err != nil {
		return nil, 0, err
	}
	ids := make([]string, 0, len(agents))
	for _, a := range agents {
		ids = append(ids, a.ID)
	}
	extraMap := map[string]manage.AgentExtra{}
	if len(ids) > 0 {
		var extras []manage.AgentExtra
		if err := r.db.WithContext(ctx).Where("agent_id IN ?", ids).Find(&extras).Error; err != nil {
			return nil, 0, err
		}
		for _, e := range extras {
			extraMap[e.AgentID] = e
		}
	}
	out := make([]manage.Agent, 0, len(agents))
	for _, a := range agents {
		out = append(out, manage.Agent{
			AiAgent:    a,
			AgentExtra: extraMap[a.ID],
		})
	}
	return out, total, nil
}

func (r *agentRepo) ListByUserID(ctx context.Context, userID int64, page common.Page) ([]manage.Agent, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var agents []xiaozhi.AiAgent
	if err := db.Scopes(page.Paginate()).Find(&agents).Error; err != nil {
		return nil, 0, err
	}
	ids := make([]string, 0, len(agents))
	for _, a := range agents {
		ids = append(ids, a.ID)
	}
	extraMap := map[string]manage.AgentExtra{}
	if len(ids) > 0 {
		var extras []manage.AgentExtra
		if err := r.db.WithContext(ctx).Where("agent_id IN ?", ids).Find(&extras).Error; err != nil {
			return nil, 0, err
		}
		for _, e := range extras {
			extraMap[e.AgentID] = e
		}
	}
	out := make([]manage.Agent, 0, len(agents))
	for _, a := range agents {
		out = append(out, manage.Agent{
			AiAgent:    a,
			AgentExtra: extraMap[a.ID],
		})
	}
	return out, total, nil
}

func (r *agentRepo) Search(ctx context.Context, name string, page common.Page) ([]manage.Agent, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{}).Where("agent_name LIKE ?", "%"+name+"%")
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var agents []xiaozhi.AiAgent
	if err := db.Scopes(page.Paginate()).Find(&agents).Error; err != nil {
		return nil, 0, err
	}
	return r.attachExtras(ctx, agents, total)
}

func (r *agentRepo) SearchByUserID(ctx context.Context, userID int64, name string, page common.Page) ([]manage.Agent, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{}).
		Where("user_id = ?", userID).
		Where("agent_name LIKE ?", "%"+name+"%")
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var agents []xiaozhi.AiAgent
	if err := db.Scopes(page.Paginate()).Find(&agents).Error; err != nil {
		return nil, 0, err
	}
	return r.attachExtras(ctx, agents, total)
}

func (r *agentRepo) ListByAuditStatus(ctx context.Context, status *int, name string, page common.Page) ([]manage.Agent, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{}).
		Joins("JOIN asp_agent_extras ON asp_agent_extras.agent_id = ai_agent.id")

	if status != nil {
		db = db.Where("asp_agent_extras.audit_status = ?", *status)
	}
	if name != "" {
		db = db.Where("ai_agent.agent_name LIKE ?", "%"+name+"%")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var agents []xiaozhi.AiAgent
	if err := db.Scopes(page.Paginate()).Find(&agents).Error; err != nil {
		return nil, 0, err
	}

	return r.attachExtras(ctx, agents, total)
}

func (r *agentRepo) UpdateAuditStatus(ctx context.Context, id string, status int) error {
	return r.db.WithContext(ctx).Model(&manage.AgentExtra{}).
		Where("agent_id = ?", id).
		Update("audit_status", status).Error
}

func (r *agentRepo) attachExtras(ctx context.Context, agents []xiaozhi.AiAgent, total int64) ([]manage.Agent, int64, error) {
	ids := make([]string, 0, len(agents))
	for _, a := range agents {
		ids = append(ids, a.ID)
	}
	extraMap := map[string]manage.AgentExtra{}
	if len(ids) > 0 {
		var extras []manage.AgentExtra
		if err := r.db.WithContext(ctx).Where("agent_id IN ?", ids).Find(&extras).Error; err != nil {
			return nil, 0, err
		}
		for _, e := range extras {
			extraMap[e.AgentID] = e
		}
	}
	out := make([]manage.Agent, 0, len(agents))
	for _, a := range agents {
		out = append(out, manage.Agent{
			AiAgent:    a,
			AgentExtra: extraMap[a.ID],
		})
	}
	return out, total, nil
}

func (r *agentRepo) Update(ctx context.Context, agent *manage.Agent) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Save(&agent.AiAgent).Error; err != nil {
		tx.Rollback()
		return err
	}
	var existing manage.AgentExtra
	err := tx.Where("agent_id = ?", agent.AiAgent.ID).First(&existing).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}
	if err == gorm.ErrRecordNotFound {
		newExtra := manage.AgentExtra{
			AgentID:   agent.AiAgent.ID,
			Extra:     agent.AgentExtra.Extra,
			AvatarURL: agent.AgentExtra.AvatarURL,
			Emotion:   agent.AgentExtra.Emotion,
		}
		if err := tx.Create(&newExtra).Error; err != nil {
			tx.Rollback()
			return err
		}
	} else {
		updates := map[string]interface{}{
			"extra":      agent.AgentExtra.Extra,
			"avatar_url": agent.AgentExtra.AvatarURL,
			"emotion":    agent.AgentExtra.Emotion,
		}
		if err := tx.Model(&manage.AgentExtra{}).Where("agent_id = ?", agent.AiAgent.ID).
			Updates(updates).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func (r *agentRepo) Delete(ctx context.Context, id string) error {
	// 0. 检查是否存在
	var count int64
	if err := r.db.WithContext(ctx).Model(&xiaozhi.AiAgent{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}

	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	// 1. 硬删除 asp_agent_extras (解决外键约束问题，需先于主表删除)
	if err := tx.Unscoped().Where("agent_id = ?", id).Delete(&manage.AgentExtra{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	// 2. 删除 ai_agent
	if err := tx.Delete(&xiaozhi.AiAgent{}, "id = ?", id).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
