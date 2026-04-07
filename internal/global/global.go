package global

import (
	"ASP/internal/config"
	"ASP/pkg/cos"
	"ASP/pkg/jwt"
	"ASP/pkg/llm"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	DB           *gorm.DB
	Config       *config.Config
	Log          *zap.Logger
	Viper        *viper.Viper
	Redis        *redis.Client
	Router       *gin.Engine
	JWTBlocklist *jwt.TokenBlocklist
	COS          *cos.Client
	LLM          *llm.Client
)
