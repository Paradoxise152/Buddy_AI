package repo

import (
	"context"
	"time"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"

	"gorm.io/gorm"
)

type UsageLogRepo interface {
	Create(ctx context.Context, log *manage.UsageLog) error
	CreateBatch(ctx context.Context, logs []*manage.UsageLog) error

	List(ctx context.Context, page common.Page) ([]manage.UsageLog, int64, error)
	ListByUser(ctx context.Context, userID uint, page common.Page) ([]manage.UsageLog, int64, error)
	ListBySN(ctx context.Context, sn string, page common.Page) ([]manage.UsageLog, int64, error)
	ListByAgent(ctx context.Context, agentID string, page common.Page) ([]manage.UsageLog, int64, error)
	ListByTimeRange(ctx context.Context, from, to time.Time, page common.Page) ([]manage.UsageLog, int64, error)

	SumUsageByUser(ctx context.Context, userID uint, from, to time.Time) (int64, error)
	SumUsageBySN(ctx context.Context, sn string, from, to time.Time) (int64, error)
	DailyUsageByUser(ctx context.Context, userID uint, from, to time.Time) ([]UsageDailyStat, error)
	DailyUsageBySN(ctx context.Context, sn string, from, to time.Time) ([]UsageDailyStat, error)
}

type usageLogRepo struct {
	db *gorm.DB
}

func NewUsageLogRepo(db *gorm.DB) UsageLogRepo {
	return &usageLogRepo{db: db}
}

func (r *usageLogRepo) Create(ctx context.Context, log *manage.UsageLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *usageLogRepo) CreateBatch(ctx context.Context, logs []*manage.UsageLog) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Create(&logs).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (r *usageLogRepo) List(ctx context.Context, page common.Page) ([]manage.UsageLog, int64, error) {
	var total int64
	var list []manage.UsageLog
	tx := r.db.WithContext(ctx).Model(&manage.UsageLog{})
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *usageLogRepo) ListByUser(ctx context.Context, userID uint, page common.Page) ([]manage.UsageLog, int64, error) {
	var total int64
	var list []manage.UsageLog
	tx := r.db.WithContext(ctx).Model(&manage.UsageLog{}).Where("user_id = ?", userID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *usageLogRepo) ListBySN(ctx context.Context, sn string, page common.Page) ([]manage.UsageLog, int64, error) {
	var total int64
	var list []manage.UsageLog
	tx := r.db.WithContext(ctx).Model(&manage.UsageLog{}).Where("sn = ?", sn)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *usageLogRepo) ListByAgent(ctx context.Context, agentID string, page common.Page) ([]manage.UsageLog, int64, error) {
	var total int64
	var list []manage.UsageLog
	tx := r.db.WithContext(ctx).Model(&manage.UsageLog{}).Where("agent_id = ?", agentID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *usageLogRepo) ListByTimeRange(ctx context.Context, from, to time.Time, page common.Page) ([]manage.UsageLog, int64, error) {
	var total int64
	var list []manage.UsageLog
	tx := r.db.WithContext(ctx).Model(&manage.UsageLog{}).Where("time BETWEEN ? AND ?", from, to)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *usageLogRepo) SumUsageByUser(ctx context.Context, userID uint, from, to time.Time) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&manage.UsageLog{}).
		Select("COALESCE(SUM(usage),0)").Where("user_id = ? AND time BETWEEN ? AND ?", userID, from, to).
		Scan(&total).Error
	return total, err
}

func (r *usageLogRepo) SumUsageBySN(ctx context.Context, sn string, from, to time.Time) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&manage.UsageLog{}).
		Select("COALESCE(SUM(usage),0)").Where("sn = ? AND time BETWEEN ? AND ?", sn, from, to).
		Scan(&total).Error
	return total, err
}

type UsageDailyStat struct {
	Day   string
	Total int64
}

func (r *usageLogRepo) DailyUsageByUser(ctx context.Context, userID uint, from, to time.Time) ([]UsageDailyStat, error) {
	var stats []UsageDailyStat
	err := r.db.WithContext(ctx).Model(&manage.UsageLog{}).
		Select("DATE(time) as day, SUM(usage) as total").
		Where("user_id = ? AND time BETWEEN ? AND ?", userID, from, to).
		Group("day").Order("day ASC").
		Scan(&stats).Error
	return stats, err
}

func (r *usageLogRepo) DailyUsageBySN(ctx context.Context, sn string, from, to time.Time) ([]UsageDailyStat, error) {
	var stats []UsageDailyStat
	err := r.db.WithContext(ctx).Model(&manage.UsageLog{}).
		Select("DATE(time) as day, SUM(usage) as total").
		Where("sn = ? AND time BETWEEN ? AND ?", sn, from, to).
		Group("day").Order("day ASC").
		Scan(&stats).Error
	return stats, err
}
