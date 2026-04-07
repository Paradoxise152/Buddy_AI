package admin

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/global"
	"ASP/internal/model/manage"
	"ASP/internal/service/admin"
	"errors"
	"net/http"
	"strings"
	"time"

	"ASP/internal/repo"
	"ASP/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type AdminUserHandler struct {
	srv admin.AdminUserService
}

func NewAdminUserHandler(srv admin.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{srv: srv}
}

// Register 用户注册
// @Summary      管理员 - 注册
// @Description  Register a new admin user with username, password and email
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        request body request.RegisterRequest true "Register Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/register [post]
func (h *AdminUserHandler) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := &manage.AdminUser{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
	}

	if err := h.srv.Register(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "User registered successfully"})
}

// Login 用户登录
// @Summary      管理员 - 登录
// @Description  Login with username and password to get JWT token
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        request body request.LoginRequest true "Login Request"
// @Success      200  {object}  response.LoginResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/login [post]
func (h *AdminUserHandler) Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, token, err := h.srv.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) || errors.Is(err, admin.ErrPasswordIncorrect) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response.LoginResponse{
		Token: token,
		User: response.AdminUserResponse{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
		},
	})
}

// Logout 用户登出
// @Summary      管理员 - 登出
// @Description  Logout current admin user and revoke current JWT token
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer {token}"
// @Success      200  {object}  response.LogoutResponse
// @Failure      401  {object}  map[string]string
// @Router       /admin/logout [post]
func (h *AdminUserHandler) Logout(c *gin.Context) {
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

	c.JSON(http.StatusOK, response.LogoutResponse{
		Msg: "Logged out successfully",
	})
}

// UpdateProfile 管理员更新个人信息
// @Summary      管理员 - 更新个人信息
// @Description  Update admin username and email
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        request body request.AdminUpdateProfileRequest true "Update Profile Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/profile [put]
func (h *AdminUserHandler) UpdateProfile(c *gin.Context) {
	var req request.AdminUpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var uid uint
	switch v := userID.(type) {
	case uint:
		uid = v
	case float64:
		uid = uint(v)
	case int:
		uid = uint(v)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	if err := h.srv.UpdateProfile(c.Request.Context(), uid, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Profile updated successfully"})
}

// UpdatePassword 管理员更新密码
// @Summary      管理员 - 更新密码
// @Description  Update password and logout (revoke token)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Param        request body request.AdminUpdatePasswordRequest true "Update Password Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/profile/password [put]
func (h *AdminUserHandler) UpdatePassword(c *gin.Context) {
	var req request.AdminUpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var uid uint
	switch v := userID.(type) {
	case uint:
		uid = v
	case float64:
		uid = uint(v)
	case int:
		uid = uint(v)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	if err := h.srv.ChangePassword(c.Request.Context(), uid, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Logout Logic (Revoke Token)
	authHeader := c.Request.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString := parts[1]
			j := jwt.NewJWT(global.Config.JWT.Secret, global.Config.JWT.Expire, global.Config.JWT.Issuer)
			claims, err := j.ParseToken(tokenString)
			if err == nil {
				exp := time.Now().Add(time.Duration(global.Config.JWT.Expire) * time.Second)
				if claims.ExpiresAt != nil {
					exp = claims.ExpiresAt.Time
				}
				if global.JWTBlocklist != nil {
					global.JWTBlocklist.Block(tokenString, exp)
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Password updated and logged out successfully"})
}
