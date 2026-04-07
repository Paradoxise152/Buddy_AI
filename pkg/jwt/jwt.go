package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT 定义 JWT 操作接口
type JWT interface {
	GenerateToken(userID uint, role string) (string, error)
	ParseToken(tokenString string) (*CustomClaims, error)
}

// CustomClaims 自定义 Claims
type CustomClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type jwtClient struct {
	key    []byte
	expire int64
	issuer string
}

// NewJWT 创建 JWT 实例
func NewJWT(secret string, expire int64, issuer string) JWT {
	return &jwtClient{
		key:    []byte(secret),
		expire: expire,
		issuer: issuer,
	}
}

// GenerateToken 生成 Token
func (j *jwtClient) GenerateToken(userID uint, role string) (string, error) {
	claims := CustomClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.expire) * time.Second)),
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.key)
}

// ParseToken 解析 Token
func (j *jwtClient) ParseToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return j.key, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
