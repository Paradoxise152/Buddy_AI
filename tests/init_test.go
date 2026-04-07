package tests

import (
	"ASP/internal/global"
	"ASP/internal/initialize"
	"os"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

// TestInitializeIntegration tests the initialization of all components.
// Note: This requires MySQL and Redis to be running (e.g., via docker-compose).
func TestInitializeIntegration(t *testing.T) {
	if os.Getenv("INTEGRATION_TESTS") != "1" {
		t.Skip("set INTEGRATION_TESTS=1 to run integration initialization tests")
	}

	// 1. Setup Config Path
	// Since tests run in the tests directory (one level deep), we need to add the project root to config path
	viper.AddConfigPath("../")

	// 2. Initialize Config
	initialize.Config()
	assert.NotNil(t, global.Config, "Global Config should not be nil")
	assert.NotNil(t, global.Viper, "Global Viper should not be nil")

	// 3. Initialize Logger
	initialize.Logger()
	assert.NotNil(t, global.Log, "Global Log should not be nil")

	// 4. Initialize Database
	initialize.Gorm()
	if global.DB == nil {
		t.Log("Warning: Global DB is nil. Is MySQL running?")
		assert.Fail(t, "Global DB is nil - failed to connect to MySQL")
	} else {
		assert.NotNil(t, global.DB, "Global DB should not be nil")
		sqlDB, err := global.DB.DB()
		assert.NoError(t, err)
		err = sqlDB.Ping()
		assert.NoError(t, err, "Should be able to ping database")
	}

	// 5. Initialize Redis
	initialize.Redis()
	if global.Redis == nil {
		t.Log("Warning: Global Redis is nil. Is Redis running?")
		assert.Fail(t, "Global Redis is nil - failed to connect to Redis")
	} else {
		assert.NotNil(t, global.Redis, "Global Redis should not be nil")
	}

	// 6. Initialize JWT
	jwtService := initialize.JWT()
	assert.NotNil(t, jwtService, "JWT Service should not be nil")

	// Verify JWT configuration was loaded correctly
	assert.NotEmpty(t, global.Config.JWT.Secret, "JWT Secret should not be empty")
	assert.NotEmpty(t, global.Config.JWT.Issuer, "JWT Issuer should not be empty")
	assert.True(t, global.Config.JWT.Expire > 0, "JWT Expiration should be greater than 0")

	// Verify JWT functionality
	token, err := jwtService.GenerateToken(1, "test-role")
	assert.NoError(t, err, "Should generate token without error")
	assert.NotEmpty(t, token, "Token should not be empty")

	claims, err := jwtService.ParseToken(token)
	assert.NoError(t, err, "Should parse token without error")
	assert.NotNil(t, claims, "Claims should not be nil")
	assert.Equal(t, uint(1), claims.UserID, "UserID in claims should match")
	assert.Equal(t, "test-role", claims.Role, "Role in claims should match")
}

// Helper to ensure we don't pollute the actual environment or fail if config is missing
func TestMain(m *testing.M) {
	// Setup logic if needed
	code := m.Run()
	// Teardown logic if needed
	os.Exit(code)
}
