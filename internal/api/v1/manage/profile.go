package manage

import (
	"net/http"
	"strings"
	"time"

	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/global"
	"ASP/internal/service/manage"
	"ASP/pkg/jwt"

	"github.com/gin-gonic/gin"
)

var _ = response.ClientProfileResponse{} // Force import

type ClientProfileHandler struct {
	srv manage.ClientProfileService
}

func NewClientProfileHandler(srv manage.ClientProfileService) *ClientProfileHandler {
	return &ClientProfileHandler{srv: srv}
}

// UpdateProfile 客户更新个人信息
// @Summary      客户 - 更新个人信息
// @Description  Update client username and email
// @Tags         client_profile
// @Accept       json
// @Produce      json
// @Param        request body request.ClientUpdateProfileRequest true "Update Profile Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/profile [put]
func (h *ClientProfileHandler) UpdateProfile(c *gin.Context) {
	var req request.ClientUpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// userID usually comes as float64 from JSON unmarshalling or specific type from JWT claims
	// Adjust casting based on your JWT implementation. safely assuming uint for now based on GORM model
	// If it fails, we might need type assertion switch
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

// GetProfile 获取客户个人信息
// @Summary      客户 - 获取个人信息
// @Description  Get client profile including stats and benefit info
// @Tags         client_profile
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.ClientProfileResponse
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/profile [get]
func (h *ClientProfileHandler) GetProfile(c *gin.Context) {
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

	resp, err := h.srv.GetProfile(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// UpdatePassword 客户更新密码
// @Summary      客户 - 更新密码
// @Description  Update password and logout (revoke token)
// @Tags         client_profile
// @Accept       json
// @Produce      json
// @Param        request body request.ClientUpdatePasswordRequest true "Update Password Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/password [put]
func (h *ClientProfileHandler) UpdatePassword(c *gin.Context) {
	var req request.ClientUpdatePasswordRequest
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

	if err := h.srv.UpdatePassword(c.Request.Context(), uid, req); err != nil {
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
