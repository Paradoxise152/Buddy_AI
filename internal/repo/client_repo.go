package repo

import (
	"context"
	"errors"
	"time"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"

	"gorm.io/gorm"
)

type ClientRepo interface {
	// Create 创建客户
	Create(ctx context.Context, client *manage.Client) error
	// GetByID 根据主键ID获取客户
	GetByID(ctx context.Context, id uint) (*manage.Client, error)
	// GetByClientID 根据客户ID获取客户信息
	GetByClientID(ctx context.Context, clientID string) (*manage.Client, error)
	// GetByUsername 根据客户名称获取客户信息
	GetByUsername(ctx context.Context, username string) (*manage.Client, error)
	// GetByEmail 根据客户邮箱获取客户信息
	GetByEmail(ctx context.Context, email string) (*manage.Client, error)
	// GetByXiaozhiUserID 根据小智用户ID获取客户信息
	GetByXiaozhiUserID(ctx context.Context, xiaozhiUserID uint) (*manage.Client, error)

	// List 列出客户信息(当前页内容，总记录数量)
	List(ctx context.Context, page common.Page) ([]manage.Client, int64, error)
	// SearchByUsername 根据名称模糊搜索客户
	SearchByUsername(ctx context.Context, keyword string, page common.Page) ([]manage.Client, int64, error)

	// Enable 启用
	Enable(ctx context.Context, id int64) error
	// Disable 禁用
	Disable(ctx context.Context, id int64) error
	// SoftDelete 软删除
	SoftDelete(ctx context.Context, id int64) error

	// UpdatePassword 更新密码
	UpdatePassword(ctx context.Context, id int64, hashed string) error
	// UpdateBenefit 更新权益
	UpdateBenefit(ctx context.Context, id int64, benefit *manage.ClientBenefit) error
	// UpdateMembership 更新会员信息（开始时间）
	UpdateMembership(ctx context.Context, id int64, durationMonths int) error
	// UpdateName 更新名称
	UpdateName(ctx context.Context, id int64, name string) error
	// UpdateEmail 更新邮箱
	UpdateEmail(ctx context.Context, id int64, email string) error
}

type clientRepo struct {
	db        *gorm.DB
	xiaozhiDB *gorm.DB
}

// NewClientRepo 创建ClientRepo实例
func NewClientRepo(db *gorm.DB, xiaozhiDB *gorm.DB) ClientRepo {
	return &clientRepo{
		db:        db,
		xiaozhiDB: xiaozhiDB,
	}
}

// Create 创建客户
func (r *clientRepo) Create(ctx context.Context, client *manage.Client) error {
	// 开启 aspTx
	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			aspTx.Rollback()
		}
	}()

	var xiaozhiTx *gorm.DB

	// 1. 在 xiaozhiDB 创建 SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx = r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}

		now := time.Now()
		// 生成唯一ID (使用纳秒级时间戳，注意高并发下可能重复，但在客户创建场景下通常安全)
		uid := now.UnixNano()

		sysUser := &xiaozhi.SysUser{
			ID:         uid,
			Username:   client.ClientUsername,
			Password:   ptrString(client.ClientPassword),
			SuperAdmin: ptrInt(0), // False
			Status:     ptrInt(1), // Normal
			CreateDate: ptrTime(now),
			UpdateDate: ptrTime(now),
		}

		if err := xiaozhiTx.Create(sysUser).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}

		// 赋值给 Client
		client.XiaozhiUserID = uint(uid)
	}

	// 2. 创建 manage.Client
	if err := aspTx.Create(client).Error; err != nil {
		aspTx.Rollback()
		if xiaozhiTx != nil {
			xiaozhiTx.Rollback()
		}
		return err
	}

	// 3. 提交事务
	if xiaozhiTx != nil {
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

func (r *clientRepo) GetByID(ctx context.Context, id uint) (*manage.Client, error) {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// GetByClientID 根据客户ID获取客户信息
func (r *clientRepo) GetByClientID(ctx context.Context, clientID string) (*manage.Client, error) {
	var client manage.Client
	if err := r.db.WithContext(ctx).Where("client_id = ?", clientID).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// GetByUsername 根据客户名称获取客户信息
func (r *clientRepo) GetByUsername(ctx context.Context, username string) (*manage.Client, error) {
	var client manage.Client
	if err := r.db.WithContext(ctx).Where("client_username = ?", username).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// GetByEmail 根据客户邮箱获取客户信息
func (r *clientRepo) GetByEmail(ctx context.Context, email string) (*manage.Client, error) {
	var client manage.Client
	if err := r.db.WithContext(ctx).Where("client_email = ?", email).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *clientRepo) GetByXiaozhiUserID(ctx context.Context, xiaozhiUserID uint) (*manage.Client, error) {
	var client manage.Client
	if err := r.db.WithContext(ctx).Where("xiaozhi_user_id = ?", xiaozhiUserID).First(&client).Error; err != nil {
		return nil, err
	}
	return &client, nil
}

// List 列出客户信息
func (r *clientRepo) List(ctx context.Context, page common.Page) ([]manage.Client, int64, error) {
	var clients []manage.Client
	var total int64

	db := r.db.WithContext(ctx).Model(&manage.Client{})

	// 统计总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	if err := db.Scopes(page.Paginate()).Find(&clients).Error; err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}

func (r *clientRepo) SearchByUsername(ctx context.Context, keyword string, page common.Page) ([]manage.Client, int64, error) {
	var clients []manage.Client
	var total int64
	pattern := "%" + keyword + "%"
	tx := r.db.WithContext(ctx).Model(&manage.Client{}).Where("client_username LIKE ?", pattern)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&clients).Error; err != nil {
		return nil, 0, err
	}
	return clients, total, nil
}

// Enable 启用
func (r *clientRepo) Enable(ctx context.Context, id int64) error {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return err
	}

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	if err := aspTx.Model(&client).Update("status", 1).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// Sync to SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}
		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", client.XiaozhiUserID).
			Update("status", 1).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

// Disable 禁用
func (r *clientRepo) Disable(ctx context.Context, id int64) error {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return err
	}

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	if err := aspTx.Model(&client).Update("status", 2).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// Sync to SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}
		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", client.XiaozhiUserID).
			Update("status", 0).Error; err != nil { // SysUser 0 is disable/stop
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

// SoftDelete 软删除
func (r *clientRepo) SoftDelete(ctx context.Context, id int64) error {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return err
	}

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	if err := aspTx.Delete(&manage.Client{}, id).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// Sync to SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}
		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", client.XiaozhiUserID).
			Updates(map[string]interface{}{
				"status":      0,
				"password":    "Deleted",
				"update_date": time.Now(),
			}).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

// UpdatePassword 更新密码
func (r *clientRepo) UpdatePassword(ctx context.Context, id int64, hashed string) error {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return err
	}

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	if err := aspTx.Model(&manage.Client{}).Where("id = ?", id).Update("client_password", hashed).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// Sync to SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}
		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", client.XiaozhiUserID).
			Updates(map[string]interface{}{
				"password":    hashed,
				"update_date": time.Now(),
			}).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

// UpdateBenefit 更新权益
func (r *clientRepo) UpdateBenefit(ctx context.Context, id int64, benefit *manage.ClientBenefit) error {
	if benefit == nil {
		return errors.New("benefit cannot be nil")
	}
	return r.db.WithContext(ctx).Model(&manage.Client{}).Where("id = ?", id).Update("default_benefit_id", benefit.ID).Error
}

// UpdateMembership 根据传入的会员时长（月）计算过期时间并更新
func (r *clientRepo) UpdateMembership(ctx context.Context, id int64, durationMonths int) error {
	expireAt := time.Now().AddDate(0, durationMonths, 0)
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Model(&manage.Client{}).Where("id = ?", id).Update("benefit_expire_at", expireAt).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Model(&manage.Client{}).Where("id = ?", id).Update("benefit_duration_months", durationMonths).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

// UpdateName 更新名称
func (r *clientRepo) UpdateName(ctx context.Context, id int64, name string) error {
	var client manage.Client
	if err := r.db.WithContext(ctx).First(&client, id).Error; err != nil {
		return err
	}

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	if err := aspTx.Model(&manage.Client{}).Where("id = ?", id).Update("client_username", name).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// Sync to SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}
		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", client.XiaozhiUserID).
			Updates(map[string]interface{}{
				"username":    name,
				"update_date": time.Now(),
			}).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}
		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	return aspTx.Commit().Error
}

func (r *clientRepo) UpdateEmail(ctx context.Context, id int64, email string) error {
	return r.db.WithContext(ctx).Model(&manage.Client{}).Where("id = ?", id).Update("client_email", email).Error
}
