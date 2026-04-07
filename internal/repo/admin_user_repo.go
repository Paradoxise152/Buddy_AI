package repo

import (
	"ASP/internal/model/manage"
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

// AdminUserRepository 定义AdminUser仓库接口
type AdminUserRepository interface {
	Create(ctx context.Context, user *manage.AdminUser) error
	Delete(ctx context.Context, id uint) error
	UpdatePassword(ctx context.Context, id uint, password string) error
	UpdateProfile(ctx context.Context, id uint, username, email string) error
	GetByUsername(ctx context.Context, username string) (*manage.AdminUser, error)
	GetByID(ctx context.Context, id uint) (*manage.AdminUser, error)
	GetByEmail(ctx context.Context, email string) (*manage.AdminUser, error)
}

// adminUserRepository AdminUserRepository的实现
type adminUserRepository struct {
	db *gorm.DB
}

// NewAdminUserRepository 创建AdminUserRepository实例
func NewAdminUserRepository(db *gorm.DB) AdminUserRepository {
	return &adminUserRepository{db: db}
}

// Create 创建新用户
func (r *adminUserRepository) Create(ctx context.Context, user *manage.AdminUser) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// Delete 删除用户
func (r *adminUserRepository) Delete(ctx context.Context, id uint) error {
	// GORM 默认使用软删除，因为 AdminUser 包含了 gorm.Model
	return r.db.WithContext(ctx).Delete(&manage.AdminUser{}, id).Error
}

// UpdatePassword 修改密码
// 注意：这里的 password 应该是已经加密过的字符串
func (r *adminUserRepository) UpdatePassword(ctx context.Context, id uint, password string) error {
	return r.db.WithContext(ctx).Model(&manage.AdminUser{}).Where("id = ?", id).Update("password", password).Error
}

// UpdateProfile 更新用户名和邮箱
func (r *adminUserRepository) UpdateProfile(ctx context.Context, id uint, username, email string) error {
	return r.db.WithContext(ctx).Model(&manage.AdminUser{}).Where("id = ?", id).Updates(map[string]interface{}{
		"username": username,
		"email":    email,
	}).Error
}

// GetByUsername 根据用户名获取用户 (用于登陆)
func (r *adminUserRepository) GetByUsername(ctx context.Context, username string) (*manage.AdminUser, error) {
	var user manage.AdminUser
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

// GetByID 根据ID获取用户
func (r *adminUserRepository) GetByID(ctx context.Context, id uint) (*manage.AdminUser, error) {
	var user manage.AdminUser
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *adminUserRepository) GetByEmail(ctx context.Context, email string) (*manage.AdminUser, error) {
	var user manage.AdminUser
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
