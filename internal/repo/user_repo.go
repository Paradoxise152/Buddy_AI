package repo

import (
	"context"
	"time"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"

	"gorm.io/gorm"
)

type UserRepo interface {
	Create(ctx context.Context, user *manage.User) error
	Update(ctx context.Context, user *manage.User) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*manage.User, error)
	GetByUsername(ctx context.Context, username string) (*manage.User, error)
	List(ctx context.Context, page common.Page) ([]manage.User, int64, error)
	UpdatePassword(ctx context.Context, id uint, newPassword string) error
}

type userRepo struct {
	db        *gorm.DB
	xiaozhiDB *gorm.DB
}

func NewUserRepo(db *gorm.DB, xiaozhiDB *gorm.DB) UserRepo {
	return &userRepo{
		db:        db,
		xiaozhiDB: xiaozhiDB,
	}
}

// Create 同时在 asp_users 和 sys_user 创建用户
// 强制保持 ID 一致：先创建 asp_user 获取 ID，再用该 ID 创建 sys_user
func (r *userRepo) Create(ctx context.Context, user *manage.User) error {
	// 开启双写事务
	// 注意：如果两个 DB 实例不同，无法保证原子性，这里采用 Best Effort 模式
	// 如果是同一个 DB 实例，GORM 无法自动识别跨 DB 对象事务，除非它们共享底层连接

	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			aspTx.Rollback()
		}
	}()

	// 1. 创建 manage.User
	if err := aspTx.Create(user).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// 准备 sys_user 数据
	now := time.Now()
	sysUser := &xiaozhi.SysUser{
		ID:         int64(user.ID), // 强制 ID 一致
		Username:   user.Username,
		Password:   ptrString(user.Password),
		SuperAdmin: ptrInt(0), // False
		Status:     ptrInt(1), // Normal
		CreateDate: ptrTime(now),
		UpdateDate: ptrTime(now),
		// Creator/Updater 暂时留空或根据 Context 填充，这里暂且留空
	}

	// 2. 创建 xiaozhi.SysUser
	// 如果 xiaozhiDB 为 nil，则跳过（防止 panic，虽然预期必须有）
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback() // 回滚第一个
			return xiaozhiTx.Error
		}

		if err := xiaozhiTx.Create(sysUser).Error; err != nil {
			xiaozhiTx.Rollback()
			aspTx.Rollback()
			return err
		}

		if err := xiaozhiTx.Commit().Error; err != nil {
			aspTx.Rollback()
			return err
		}
	}

	// 提交第一个事务
	if err := aspTx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// Update 更新用户信息
// 注意：如果 Username 变更，两边都要更新
func (r *userRepo) Update(ctx context.Context, user *manage.User) error {
	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	// 1. 更新 manage.User
	if err := aspTx.Save(user).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// 2. 更新 xiaozhi.SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}

		updates := map[string]interface{}{
			"username":    user.Username,
			"password":    user.Password, // 假设这里已经是加密后的
			"update_date": time.Now(),
		}

		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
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

// Delete 软删除 manage.User，停用 sys_user
func (r *userRepo) Delete(ctx context.Context, id uint) error {
	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	// 1. 软删除 manage.User
	if err := aspTx.Delete(&manage.User{}, id).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// 2. 停用 xiaozhi.SysUser, 密码改为Deleted
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}

		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":      0,
				"update_date": time.Now(),
				"password":    "Deleted",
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

func (r *userRepo) GetByID(ctx context.Context, id uint) (*manage.User, error) {
	var user manage.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) GetByUsername(ctx context.Context, username string) (*manage.User, error) {
	var user manage.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) List(ctx context.Context, page common.Page) ([]manage.User, int64, error) {
	var users []manage.User
	var total int64
	db := r.db.WithContext(ctx).Model(&manage.User{})

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Scopes(page.Paginate()).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepo) UpdatePassword(ctx context.Context, id uint, newPassword string) error {
	aspTx := r.db.WithContext(ctx).Begin()
	if aspTx.Error != nil {
		return aspTx.Error
	}

	// 1. 更新 manage.User
	if err := aspTx.Model(&manage.User{}).Where("id = ?", id).Update("password", newPassword).Error; err != nil {
		aspTx.Rollback()
		return err
	}

	// 2. 更新 xiaozhi.SysUser
	if r.xiaozhiDB != nil {
		xiaozhiTx := r.xiaozhiDB.WithContext(ctx).Begin()
		if xiaozhiTx.Error != nil {
			aspTx.Rollback()
			return xiaozhiTx.Error
		}

		if err := xiaozhiTx.Model(&xiaozhi.SysUser{}).Where("id = ?", id).
			Updates(map[string]interface{}{
				"password":    newPassword,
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
