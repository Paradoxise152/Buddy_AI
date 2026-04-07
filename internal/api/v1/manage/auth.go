package manage

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/global"
	"ASP/internal/service/manage"
	"ASP/pkg/jwt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ClientAuthHandler struct {
	srv manage.ClientAuthService
}

func NewClientAuthHandler(srv manage.ClientAuthService) *ClientAuthHandler {
	return &ClientAuthHandler{srv: srv}
}

// Login 客户登录
// @Summary      客户 - 登录
// @Description  Login with username and password to get JWT token
// @Tags         client_auth
// @Accept       json
// @Produce      json
// @Param        request body request.ClientLoginRequest true "Login Request"
// @Success      200  {object}  response.ClientLoginResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/login [post]
func (h *ClientAuthHandler) Login(c *gin.Context) {
	var req request.ClientLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, token, err := h.srv.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	c.JSON(http.StatusOK, response.ClientLoginResponse{
		Token: token,
		User: response.ClientResponse{
			ID:             client.ID,
			ClientUsername: client.ClientUsername,
			ClientEmail:    client.ClientEmail,
			Status:         client.Status,
			CreatedAt:      client.CreatedAt,
		},
	})
}

// Logout 客户登出
// @Summary      客户 - 登出
// @Description  Logout current client and revoke current JWT token
// @Tags         client_auth
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer {token}"
// @Success      200  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Router       /manage/client/logout [post]
func (h *ClientAuthHandler) Logout(c *gin.Context) {
	authHeader := c.Request.Header.Get("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is missing"})
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && parts[0] == "Bearer") {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
		return
	}

	tokenString := parts[1]

	j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
		return
	}

	exp := time.Now().Add(time.Duration(global.Config.JWT.Expire) * time.Second)
	if claims.ExpiresAt != nil {
		exp = claims.ExpiresAt.Time
	}

	if global.JWTBlocklist != nil {
		global.JWTBlocklist.Block(tokenString, exp)
	}

	c.JSON(http.StatusOK, gin.H{
		"msg": "Logged out successfully",
	})
}
