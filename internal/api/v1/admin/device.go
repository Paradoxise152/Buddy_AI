package admin

import (
	_ "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	_ "ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminDeviceHandler struct {
	srv manage.DeviceManageService
}

func NewAdminDeviceHandler(srv manage.DeviceManageService) *AdminDeviceHandler {
	return &AdminDeviceHandler{srv: srv}
}

// Create 创建设备
// @Summary      设备管理 - 创建设备
// @Description  Create a new device
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        request body request.CreateDeviceRequest true "Create Device Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/device/create [post]
func (h *AdminDeviceHandler) Create(c *gin.Context) {
	var req request.CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.srv.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "created", "id": id})
}

// Update 更新设备
// @Summary      设备管理 - 更新设备
// @Description  Update device details
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        id      path      string                       true "Device ID"
// @Param        request body      request.UpdateDeviceRequest  true "Update Device Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/update/{id} [put]
func (h *AdminDeviceHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req request.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.srv.Update(c.Request.Context(), id, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Enable 启用设备
// @Summary      设备管理 - 启用设备
// @Description  Enable device by ID
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        id      path      string  true "Device ID"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/enable/{id} [put]
func (h *AdminDeviceHandler) Enable(c *gin.Context) {
	id := c.Param("id")
	if err := h.srv.Enable(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// Disable 禁用设备
// @Summary      设备管理 - 禁用设备
// @Description  Disable device by ID
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        id      path      string  true "Device ID"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/disable/{id} [put]
func (h *AdminDeviceHandler) Disable(c *gin.Context) {
	id := c.Param("id")
	if err := h.srv.Disable(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// Activate 激活设备
// @Summary      设备管理 - 激活设备
// @Description  Activate device by ID
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        id      path      string  true "Device ID"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/activate/{id} [put]
func (h *AdminDeviceHandler) Activate(c *gin.Context) {
	id := c.Param("id")
	if err := h.srv.Activate(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "activated"})
}

// List 设备列表
// @Summary      设备管理 - 设备列表
// @Description  List devices with pagination and search
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index"
// @Param        page_size  query     int     false "Page size"
// @Param        sort       query     string  false "Sort field"
// @Param        desc       query     bool    false "Sort descending"
// @Param        device_model_id query int    false "Device Model ID"
// @Success      200        {object}  DTO.PageResult[response.DeviceResponse]
// @Failure      400        {object}  map[string]string
// @Router       /admin/device/list [get]
func (h *AdminDeviceHandler) List(c *gin.Context) {
	var req request.DeviceListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := h.srv.List(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// EnableByMac 启用设备(MAC)
// @Summary      设备管理 - 启用设备(MAC)
// @Description  Enable device by MAC
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        mac      path      string  true "Device MAC"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/enable/mac/{mac} [put]
func (h *AdminDeviceHandler) EnableByMac(c *gin.Context) {
	mac := c.Param("mac")
	if err := h.srv.EnableByMac(c.Request.Context(), mac); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// EnableBySn 启用设备(SN)
// @Summary      设备管理 - 启用设备(SN)
// @Description  Enable device by SN
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        sn       path      string  true "Device SN"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/enable/sn/{sn} [put]
func (h *AdminDeviceHandler) EnableBySn(c *gin.Context) {
	sn := c.Param("sn")
	if err := h.srv.EnableBySn(c.Request.Context(), sn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// DisableByMac 禁用设备(MAC)
// @Summary      设备管理 - 禁用设备(MAC)
// @Description  Disable device by MAC
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        mac      path      string  true "Device MAC"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/disable/mac/{mac} [put]
func (h *AdminDeviceHandler) DisableByMac(c *gin.Context) {
	mac := c.Param("mac")
	if err := h.srv.DisableByMac(c.Request.Context(), mac); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// DisableBySn 禁用设备(SN)
// @Summary      设备管理 - 禁用设备(SN)
// @Description  Disable device by SN
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        sn       path      string  true "Device SN"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/disable/sn/{sn} [put]
func (h *AdminDeviceHandler) DisableBySn(c *gin.Context) {
	sn := c.Param("sn")
	if err := h.srv.DisableBySn(c.Request.Context(), sn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// ActivateByMac 激活设备(MAC)
// @Summary      设备管理 - 激活设备(MAC)
// @Description  Activate device by MAC
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        mac      path      string  true "Device MAC"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/activate/mac/{mac} [put]
func (h *AdminDeviceHandler) ActivateByMac(c *gin.Context) {
	mac := c.Param("mac")
	if err := h.srv.ActivateByMac(c.Request.Context(), mac); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "activated"})
}

// ActivateBySn 激活设备(SN)
// @Summary      设备管理 - 激活设备(SN)
// @Description  Activate device by SN
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        sn       path      string  true "Device SN"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/device/activate/sn/{sn} [put]
func (h *AdminDeviceHandler) ActivateBySn(c *gin.Context) {
	sn := c.Param("sn")
	if err := h.srv.ActivateBySn(c.Request.Context(), sn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "activated"})
}

// GetByMac 按MAC查询
// @Summary      设备管理 - 按MAC查询
// @Description  Get device by MAC address
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        mac      path      string  true "MAC Address"
// @Success      200      {object}  response.DeviceResponse
// @Failure      400      {object}  map[string]string
// @Router       /admin/device/mac/{mac} [get]
func (h *AdminDeviceHandler) GetByMac(c *gin.Context) {
	mac := c.Param("mac")
	res, err := h.srv.GetByMac(c.Request.Context(), mac)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetBySn 按SN查询
// @Summary      设备管理 - 按SN查询
// @Description  Get device by Serial Number
// @Tags         device
// @Accept       json
// @Produce      json
// @Param        sn       path      string  true "Serial Number"
// @Success      200      {object}  response.DeviceResponse
// @Failure      400      {object}  map[string]string
// @Router       /admin/device/sn/{sn} [get]
func (h *AdminDeviceHandler) GetBySn(c *gin.Context) {
	sn := c.Param("sn")
	res, err := h.srv.GetBySn(c.Request.Context(), sn)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
