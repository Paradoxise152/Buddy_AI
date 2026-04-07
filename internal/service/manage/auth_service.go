package manage

import (
	"context"
	"errors"

	"ASP/internal/global"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	"ASP/pkg/jwt"
)

type ClientAuthService interface {
	Login(ctx context.Context, username, password string) (*manage.Client, string, error)
}

type clientAuthService struct {
	clientRepo repo.ClientRepo
}

func NewClientAuthService(clientRepo repo.ClientRepo) ClientAuthService {
	return &clientAuthService{clientRepo: clientRepo}
}

func (s *clientAuthService) Login(ctx context.Context, username, password string) (*manage.Client, string, error) {
	// 1. 查询用户
	client, err := s.clientRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, "", err
	}

	// 2. 校验状态
	if client.Status != 1 {
		return nil, "", errors.New("client account is disabled")
	}

	// 3. 校验密码
	if !client.CheckPassword(password) {
		return nil, "", errors.New("invalid password")
	}

	// 4. 生成 Token (Role: Client)
	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	// 使用 "client" 角色
	token, err := j.GenerateToken(client.ID, "client")
	if err != nil {
		return nil, "", err
	}

	return client, token, nil
}
