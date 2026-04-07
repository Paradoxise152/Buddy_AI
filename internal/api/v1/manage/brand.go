package manage

import (
	"net/http"
	"strconv"

	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"

	"github.com/gin-gonic/gin"
)

type ClientBrandHandler struct {
	srv manage.ClientBrandService
}

func NewClientBrandHandler(srv manage.ClientBrandService) *ClientBrandHandler {
	return &ClientBrandHandler{srv: srv}
}

// Create 创建品牌
// @Summary      客户 - 创建品牌
// @Description  为当前登录客户创建新品牌
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        request body request.ClientBrandCreateRequest true "创建品牌请求参数"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand [post]
func (h *ClientBrandHandler) Create(c *gin.Context) {
	var req request.ClientBrandCreateRequest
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

	if err := h.srv.CreateBrand(c.Request.Context(), clientID, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create brand: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Brand created successfully"})
}

// Delete 删除品牌
// @Summary      客户 - 删除品牌
// @Description  删除品牌（必须属于当前客户）
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "品牌ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand/{id} [delete]
func (h *ClientBrandHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	if err := h.srv.DeleteBrand(c.Request.Context(), clientID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete brand: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Brand deleted successfully"})
}

// List 列出品牌
// @Summary      客户 - 列出品牌
// @Description  列出品牌列表（包含设备数量）
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        query query request.ClientBrandListRequest true "分页参数"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand [get]
func (h *ClientBrandHandler) List(c *gin.Context) {
	var req request.ClientBrandListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pagination parameters: " + err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	list, total, err := h.srv.ListBrands(c.Request.Context(), clientID, req.ToModel())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list brands: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list": list,
		"meta": gin.H{
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// Query 搜索品牌
// @Summary      客户 - 搜索品牌
// @Description  按名称搜索品牌
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        query query request.ClientBrandSearchRequest true "搜索参数"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand/search [get]
func (h *ClientBrandHandler) Query(c *gin.Context) {
	var req request.ClientBrandSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid search parameters: " + err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	list, total, err := h.srv.SearchBrands(c.Request.Context(), clientID, req.Q, req.ToModel())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search brands: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list": list,
		"meta": gin.H{
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// Update 更新品牌
// @Summary      客户 - 更新品牌
// @Description  更新品牌信息（必须属于当前客户）
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "品牌ID"
// @Param        request body request.ClientBrandUpdateRequest true "更新品牌请求参数"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand/{id} [put]
func (h *ClientBrandHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	var req request.ClientBrandUpdateRequest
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

	if err := h.srv.UpdateBrand(c.Request.Context(), clientID, uint(id), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update brand: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "Brand updated successfully"})
}

// Get 获取品牌详情
// @Summary      客户 - 获取品牌详情
// @Description  获取品牌详情（必须属于当前客户）
// @Tags         client_brand
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "品牌ID"
// @Success      200  {object}  response.ClientBrandResponse
// @Failure      400  {object}  map[string]string
// @Failure      401  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /manage/client/brand/{id} [get]
func (h *ClientBrandHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid brand ID"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	clientID := userID.(uint)

	brand, err := h.srv.GetBrand(c.Request.Context(), clientID, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get brand: " + err.Error()})
		return
	}

	var res *response.ClientBrandResponse = brand
	c.JSON(http.StatusOK, res)
}
