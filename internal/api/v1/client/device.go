package client

import (
	_ "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	_ "ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ClientDeviceHandler struct {
	srv manage.ClientDeviceService
}

func NewClientDeviceHandler(srv manage.ClientDeviceService) *ClientDeviceHandler {
	return &ClientDeviceHandler{srv: srv}
}

func (h *ClientDeviceHandler) getClientID(c *gin.Context) (uint, error) {
	id, exists := c.Get("userID")
	if !exists {
		return 0, http.ErrNoCookie
	}
	return id.(uint), nil
}

// List List Devices
// @Summary      客户 - 获取设备列表
// @Description  获取当前客户名下的设备列表
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "页码"
// @Param        page_size  query     int     false "每页数量"
// @Param        sort       query     string  false "排序字段"
// @Param        desc       query     bool    false "是否倒序"
// @Param        device_model_id query int    false "设备型号ID"
// @Success      200        {object}  DTO.PageResult[response.DeviceResponse]
// @Failure      400        {object}  map[string]string
// @Router       /manage/client/device/list [get]
func (h *ClientDeviceHandler) List(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req request.DeviceListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.srv.List(c.Request.Context(), clientID, req.DeviceModelID, req.PaginationRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// Create Create Device
// @Summary      客户 - 创建设备
// @Description  为当前客户创建新设备
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        request body request.CreateDeviceRequest true "创建设备请求参数"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /manage/client/device/create [post]
func (h *ClientDeviceHandler) Create(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req request.CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := h.srv.Create(c.Request.Context(), clientID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "created", "id": id})
}

// Update Update Device
// @Summary      客户 - 更新设备
// @Description  更新设备信息
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        id      path      string                       true "设备ID"
// @Param        request body      request.UpdateDeviceRequest  true "更新设备请求参数"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /manage/client/device/update/{id} [put]
func (h *ClientDeviceHandler) Update(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	var req request.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.srv.Update(c.Request.Context(), clientID, id, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Enable Enable Device
// @Summary      客户 - 启用设备
// @Description  通过ID启用设备
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        id      path      string  true "设备ID"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /manage/client/device/enable/{id} [put]
func (h *ClientDeviceHandler) Enable(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if err := h.srv.Enable(c.Request.Context(), clientID, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// Disable Disable Device
// @Summary      客户 - 禁用设备
// @Description  通过ID禁用设备
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        id      path      string  true "设备ID"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /manage/client/device/disable/{id} [put]
func (h *ClientDeviceHandler) Disable(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if err := h.srv.Disable(c.Request.Context(), clientID, id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// SetAgent Set Device Agent
// @Summary      客户 - 设置设备智能体
// @Description  为设备设置关联的智能体
// @Tags         client_device
// @Accept       json
// @Produce      json
// @Param        request body request.SetDeviceAgentRequest true "设置智能体请求参数"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /manage/client/device/set-agent [post]
func (h *ClientDeviceHandler) SetAgent(c *gin.Context) {
	clientID, err := h.getClientID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req request.SetDeviceAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.srv.SetAgent(c.Request.Context(), clientID, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "agent set"})
}
