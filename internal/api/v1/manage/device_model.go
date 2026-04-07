package manage

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ClientDeviceModelHandler struct {
	srv manage.ClientDeviceModelService
}

func NewClientDeviceModelHandler(srv manage.ClientDeviceModelService) *ClientDeviceModelHandler {
	return &ClientDeviceModelHandler{srv: srv}
}

// Create 创建设备类型
// @Summary      客户 - 创建设备类型
// @Description  创建设备类型（必须属于客户的品牌）
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        request body request.ClientDeviceModelCreateRequest true "创建设备类型请求参数"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/device-model/create [post]
func (h *ClientDeviceModelHandler) Create(c *gin.Context) {
	var req request.ClientDeviceModelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters: " + err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	if err := h.srv.Create(c.Request.Context(), clientID, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "Device model created successfully"})
}

// Update 更新设备类型
// @Summary      客户 - 更新设备类型
// @Description  更新设备类型信息（必须属于当前客户）
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "设备类型ID"
// @Param        request body request.ClientDeviceModelUpdateRequest true "更新设备类型请求参数"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/device-model/update/{id} [put]
func (h *ClientDeviceModelHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req request.ClientDeviceModelUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters: " + err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	if err := h.srv.Update(c.Request.Context(), clientID, uint(id), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "Device model updated successfully"})
}

// Delete 删除设备类型
// @Summary      客户 - 删除设备类型
// @Description  删除设备类型（必须属于当前客户，且未被设备使用）
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "设备类型ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/device-model/delete/{id} [delete]
func (h *ClientDeviceModelHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	if err := h.srv.Delete(c.Request.Context(), clientID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "Device model deleted successfully"})
}

// Search 搜索设备类型
// @Summary      客户 - 搜索设备类型
// @Description  在客户的品牌下搜索设备类型
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        query query request.ClientDeviceModelSearchRequest true "搜索参数"
// @Success      200  {object}  DTO.PageResult[response.DeviceModelResponse]
// @Failure      400  {object}  map[string]string
// @Router       /manage/client/device-model/list [get]
func (h *ClientDeviceModelHandler) Search(c *gin.Context) {
	var req request.ClientDeviceModelSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	list, total, err := h.srv.Search(c.Request.Context(), clientID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.DeviceModelResponse]{
		List: list,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// ListByBrand 按品牌列出设备类型
// @Summary      客户 - 按品牌列出设备类型
// @Description  按品牌ID列出设备类型（品牌必须属于当前客户）
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        brand_id path int true "品牌ID"
// @Param        page       query     int     false "页码"
// @Param        page_size  query     int     false "每页数量"
// @Param        sort       query     string  false "排序字段"
// @Param        desc       query     bool    false "是否倒序"
// @Success      200  {object}  DTO.PageResult[response.DeviceModelResponse]
// @Failure      400  {object}  map[string]string
// @Router       /manage/client/device-model/brand/{brand_id} [get]
func (h *ClientDeviceModelHandler) ListByBrand(c *gin.Context) {
	brandIDStr := c.Param("brand_id")
	brandID, err := strconv.Atoi(brandIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid brand_id"})
		return
	}

	var req request.ClientDeviceModelListByBrandRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	list, total, err := h.srv.ListByBrand(c.Request.Context(), clientID, uint(brandID), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.DeviceModelResponse]{
		List: list,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Get 获取设备类型详情
// @Summary      客户 - 获取设备类型详情
// @Description  获取设备类型详情（必须属于当前客户）
// @Tags         client_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "设备类型ID"
// @Success      200  {object}  response.DeviceModelResponse
// @Failure      400  {object}  map[string]string
// @Router       /manage/client/device-model/detail/{id} [get]
func (h *ClientDeviceModelHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	res, err := h.srv.Get(c.Request.Context(), clientID, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
