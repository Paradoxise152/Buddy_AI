package admin

import (
	apiReq "ASP/internal/api/v1/DTO/request"
	apiResp "ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/xiaozhi"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type VoiceHandler struct {
	svc xiaozhi.VoiceService
}

func NewVoiceHandler(svc xiaozhi.VoiceService) *VoiceHandler {
	return &VoiceHandler{svc: svc}
}

func mapVoiceError(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch {
	case errors.Is(err, xiaozhi.ErrTtsModelNotFound):
		return http.StatusBadRequest, "TTS model not found"
	case errors.Is(err, xiaozhi.ErrInvalidModelType):
		return http.StatusBadRequest, "invalid model type, must be TTS"
	case errors.Is(err, xiaozhi.ErrVoiceNotFound):
		return http.StatusNotFound, "voice not found"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

// Create 创建音色
// @Summary      音色管理 - 创建音色
// @Description  Create TTS voice bound to TTS model
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        request body      apiReq.CreateVoiceRequest true "Create Voice Request"
// @Success      200     {object}  apiResp.VoiceResponse
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Router       /manage/voice/create [post]
func (h *VoiceHandler) Create(c *gin.Context) {

	var req apiReq.CreateVoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, apiResp.VoiceResponse(*res))
}

// Update 更新音色
// @Summary      音色管理 - 更新音色
// @Description  Update TTS voice fields by ID
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        id      path      string                    true "Voice ID"
// @Param        request body      apiReq.UpdateVoiceRequest true "Update Voice Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Failure      404     {object}  map[string]string
// @Router       /manage/voice/update/{id} [put]
func (h *VoiceHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	var req apiReq.UpdateVoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	if err := h.svc.Update(c.Request.Context(), req); err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Enable 启用音色
// @Summary      音色管理 - 启用音色
// @Description  Enable TTS voice by ID
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        id   path      string true "Voice ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /manage/voice/enable/{id} [post]
func (h *VoiceHandler) Enable(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	if err := h.svc.Enable(c.Request.Context(), id); err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// Disable 禁用音色
// @Summary      音色管理 - 禁用音色
// @Description  Disable TTS voice by ID
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        id   path      string true "Voice ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /manage/voice/disable/{id} [post]
func (h *VoiceHandler) Disable(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	if err := h.svc.Disable(c.Request.Context(), id); err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// Delete 删除音色
// @Summary      音色管理 - 删除音色
// @Description  Delete TTS voice by ID
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        id   path      string true "Voice ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /manage/voice/delete/{id} [delete]
func (h *VoiceHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// Get 获取音色详情
// @Summary      音色管理 - 音色详情
// @Description  Get TTS voice detail by ID
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        id   path      string true "Voice ID"
// @Success      200  {object}  apiResp.VoiceResponse
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /manage/voice/detail/{id} [get]
func (h *VoiceHandler) Get(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	res, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		status, msg := mapVoiceError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, apiResp.VoiceResponse(*res))
}

// List 获取音色列表
// @Summary      音色管理 - 音色列表
// @Description  List TTS voices with pagination
// @Tags         voice
// @Accept       json
// @Produce      json
// @Param        tts_model_id query     string false "TTS Model ID"
// @Param        page         query     int    false "Page index (start from 1)"
// @Param        page_size    query     int    false "Page size (1-100)"
// @Success      200          {object}  map[string]interface{}
// @Failure      400          {object}  map[string]string
// @Router       /manage/voice/list [get]
func (h *VoiceHandler) List(c *gin.Context) {
	var req apiReq.ListVoiceRequest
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
