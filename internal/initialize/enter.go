package initialize

import (
	"ASP/internal/global"
	"ASP/pkg/logger"
	"fmt"

	"go.uber.org/zap"
)

// StartServer 统一初始化并启动服务
func StartServer() {
	// 1. Load Configuration
	Config()

	// 2. Initialize Logger
	Logger()
	defer logger.Sync()

	// 3. Initialize Database (MySQL)
	Gorm()

	// 4. Initialize Redis
	Redis()

	// 5. Initialize JWT Blocklist (Global singleton)
	JWTBlocklist()

	// 6. Initialize JWT (Dependency Injection)
	jwtService := JWT()
	global.Log.Info("JWT Service initialized", zap.String("issuer", global.Config.JWT.Issuer))
	_ = jwtService

	// 7. Initialize COS
	COS()

	// 8. Initialize LLM
	LLM()

	// 9. Initialize Router and start server
	router := Routers()
	global.Log.Info("Server running", zap.Int("port", global.Config.Server.Port))
	if err := router.Run(fmt.Sprintf(":%d", global.Config.Server.Port)); err != nil {
		global.Log.Fatal("Server start failed", zap.Error(err))
	}
}
