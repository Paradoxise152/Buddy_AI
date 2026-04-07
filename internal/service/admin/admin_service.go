package admin

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/model/manage"
	"context"

	"ASP/internal/global"
	"ASP/internal/repo"
	"ASP/pkg/jwt"
)

// AdminUserService 定义AdminUser服务接口
type AdminUserService interface {
	Register(ctx context.Context, user *manage.AdminUser) error
	Login(ctx context.Context, username, password string) (*manage.AdminUser, string, error)
	Remove(ctx context.Context, id uint) error
	ChangePassword(ctx context.Context, id uint, oldPassword, newPassword string) error
	UpdateProfile(ctx context.Context, id uint, req request.AdminUpdateProfileRequest) error
}

// adminUserService AdminUserService的实现
type adminUserService struct {
	repo repo.AdminUserRepository
}

// NewAdminUserService 创建AdminUserService实例
func NewAdminUserService(repo repo.AdminUserRepository) AdminUserService {
	return &adminUserService{repo: repo}
}

// Register 注册新用户
func (s *adminUserService) Register(ctx context.Context, user *manage.AdminUser) error {
	// 1. 校验用户名是否已存在
	existingUser, _ := s.repo.GetByUsername(ctx, user.Username)
	if existingUser != nil {
		return ErrUsernameExists
	}

	// 2. 校验邮箱是否已存在
	existingUser, _ = s.repo.GetByEmail(ctx, user.Email)
	if existingUser != nil {
		return ErrEmailExists
	}

	// 3. 加密密码
	if err := user.SetPassword(user.Password); err != nil {
		return err
	}
	return s.repo.Create(ctx, user)
}

// Login 用户登陆
func (s *adminUserService) Login(ctx context.Context, username, password string) (*manage.AdminUser, string, error) {
	// 1. 查询用户
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", err
	}

	// 2. 校验密码
	if !user.CheckPassword(password) {
		return nil, "", ErrPasswordIncorrect
	}

	// 3. 生成 Token
	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	token, err := j.GenerateToken(user.ID, "admin")
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

// Remove 删除用户
func (s *adminUserService) Remove(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

// ChangePassword 修改密码
func (s *adminUserService) ChangePassword(ctx context.Context, id uint, oldPassword, newPassword string) error {
	// 1. 获取用户信息
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. 校验旧密码
	if !user.CheckPassword(oldPassword) {
		return ErrPasswordIncorrect
	}

	// 3. 加密新密码
	// 临时创建一个对象来辅助加密，或者直接更新 user 对象
	if err := user.SetPassword(newPassword); err != nil {
		return err
	}

	// 4. 更新数据库
	return s.repo.UpdatePassword(ctx, id, user.Password)
}

// UpdateProfile 修改管理员自身的用户名和邮箱
func (s *adminUserService) UpdateProfile(ctx context.Context, id uint, req request.AdminUpdateProfileRequest) error {
	// 1. 校验用户是否存在
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. 校验用户名是否重复
	if existingUser, err := s.repo.GetByUsername(ctx, req.Username); err == nil {
		if existingUser.ID != id {
			return ErrUsernameExists
		}
	} else if err != repo.ErrUserNotFound {
		return err
	}

	// 3. 校验邮箱是否重复
	if existingUser, err := s.repo.GetByEmail(ctx, req.Email); err == nil {
		if existingUser.ID != id {
			return ErrEmailExists
		}
	} else if err != repo.ErrUserNotFound {
		return err
	}

	// 4. 更新数据库
	return s.repo.UpdateProfile(ctx, id, req.Username, req.Email)
}
