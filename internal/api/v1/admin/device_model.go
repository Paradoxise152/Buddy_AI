package admin

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminDeviceModelHandler struct {
	srv manage.DeviceModelService
}

func NewAdminDeviceModelHandler(srv manage.DeviceModelService) *AdminDeviceModelHandler {
	return &AdminDeviceModelHandler{srv: srv}
}

// Create 创建设备类型
// @Summary      管理员 - 创建设备类型
// @Description  Create device model
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        request body request.DeviceModelCreateRequest true "Create Request"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/create [post]
func (h *AdminDeviceModelHandler) Create(c *gin.Context) {
	var req request.DeviceModelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.srv.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": res.ID, "msg": "created"})
}

// Delete 删除设备类型
// @Summary      管理员 - 删除设备类型
// @Description  Delete device model
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/delete/{id} [delete]
func (h *AdminDeviceModelHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.srv.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// Update 修改设备类型
// @Summary      管理员 - 修改设备类型
// @Description  Update device model
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID"
// @Param        request body request.DeviceModelUpdateRequest true "Update Request"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/update/{id} [put]
func (h *AdminDeviceModelHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req request.DeviceModelUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.srv.Update(c.Request.Context(), uint(id), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// List 查询设备类型列表
// @Summary      管理员 - 查询设备类型列表
// @Description  List device models with filters (Brand, Client)
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        query query request.DeviceModelSearchRequest true "Filter Params"
// @Success      200  {object}  DTO.PageResult[response.DeviceModelResponse]
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/list [get]
func (h *AdminDeviceModelHandler) List(c *gin.Context) {
	var req request.DeviceModelSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.Search(c.Request.Context(), req)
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

// ListByBrand 查询指定品牌的设备类型列表
// @Summary      管理员 - 查询指定品牌的设备类型列表
// @Description  List device models by brand
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        query query request.DeviceModelListByBrandRequest true "Filter Params"
// @Success      200  {object}  DTO.PageResult[response.DeviceModelResponse]
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/list-by-brand [get]
func (h *AdminDeviceModelHandler) ListByBrand(c *gin.Context) {
	var req request.DeviceModelListByBrandRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.ListByBrand(c.Request.Context(), req)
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

// ListByClient 查询指定客户的设备类型列表
// @Summary      管理员 - 查询指定客户的设备类型列表
// @Description  List device models by client
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        query query request.DeviceModelListByClientRequest true "Filter Params"
// @Success      200  {object}  DTO.PageResult[response.DeviceModelResponse]
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/list-by-client [get]
func (h *AdminDeviceModelHandler) ListByClient(c *gin.Context) {
	var req request.DeviceModelListByClientRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.ListByClient(c.Request.Context(), req)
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

// Detail 查询设备类型详情
// @Summary      管理员 - 查询设备类型详情
// @Description  Get device model detail
// @Tags         admin_device_model
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID"
// @Success      200  {object}  response.DeviceModelResponse
// @Failure      400  {object}  map[string]string
// @Router       /admin/device-model/detail/{id} [get]
func (h *AdminDeviceModelHandler) Detail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	res, err := h.srv.Get(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
