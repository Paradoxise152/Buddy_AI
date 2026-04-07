package manage

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Force imports for Swagger
var _ = DTO.PageResult[response.VoiceResponse]{}

type ClientVoiceHandler struct {
	svc manage.ClientVoiceService
}

func NewClientVoiceHandler(svc manage.ClientVoiceService) *ClientVoiceHandler {
	return &ClientVoiceHandler{svc: svc}
}

func mapVoiceError(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch {
	case errors.Is(err, manage.ErrVoiceNotFound):
		return http.StatusNotFound, "voice not found"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

// List godoc
// @Summary      获取语音模型列表
// @Description  Client查询语音模型列表，支持分页
// @Tags         client_voice
// @Accept       json
// @Produce      json
// @Param        page          query     int     false "Page index (start from 1)"
// @Param        page_size     query     int     false "Page size (1-100)"
// @Param        sort          query     string  false "Sort field"
// @Param        desc          query     bool    false "Is descending"
// @Success      200           {object}  DTO.PageResult[response.VoiceResponse]
// @Failure      400           {object}  map[string]string
// @Failure      500           {object}  map[string]string
// @Router       /manage/client/voice/list [get]
func (h *ClientVoiceHandler) List(c *gin.Context) {
	var req request.ClientVoiceListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.List(c.Request.Context(), req)
	if err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, res)
}

// Detail godoc
// @Summary      获取语音模型详情
// @Description  Client获取语音模型详情
// @Tags         client_voice
// @Accept       json
// @Produce      json
// @Param        id   path      string true "Voice ID"
// @Success      200  {object}  response.VoiceResponse
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/voice/detail/{id} [get]
func (h *ClientVoiceHandler) Detail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	res, err := h.svc.Detail(c.Request.Context(), id)
	if err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, res)
}

// Search godoc
// @Summary      搜索语音模型
// @Description  Client搜索语音模型（名称或备注）
// @Tags         client_voice
// @Accept       json
// @Produce      json
// @Param        q             query     string  true  "Keyword"
// @Param        page          query     int     false "Page index (start from 1)"
// @Param        page_size     query     int     false "Page size (1-100)"
// @Param        sort          query     string  false "Sort field"
// @Param        desc          query     bool    false "Is descending"
// @Success      200           {object}  DTO.PageResult[response.VoiceResponse]
// @Failure      400           {object}  map[string]string
// @Failure      500           {object}  map[string]string
// @Router       /manage/client/voice/search [get]
func (h *ClientVoiceHandler) Search(c *gin.Context) {
	var req request.ClientVoiceSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.Search(c.Request.Context(), req)
	if err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, res)
}
