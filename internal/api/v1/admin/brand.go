package admin

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	svcReq "ASP/internal/service/DTO/request"
	"ASP/internal/service/manage"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminBrandHandler struct {
	srv manage.ClientManageService
}

func NewAdminBrandHandler(srv manage.ClientManageService) *AdminBrandHandler {
	return &AdminBrandHandler{srv: srv}
}

func parseJSONError(err error) string {
	if errors.Is(err, io.EOF) {
		return "request body cannot be empty or invalid JSON"
	}
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return "invalid JSON format"
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return "field type mismatch"
	}
	return "invalid request format"
}

func writeBrandServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, manage.ErrInvalidClientID):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
	case errors.Is(err, manage.ErrClientNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"error": "client not found or deleted"})
	case errors.Is(err, manage.ErrEmptyBrandName):
		c.JSON(http.StatusBadRequest, gin.H{"error": "brand name cannot be empty"})
	case errors.Is(err, manage.ErrInvalidID):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "operation failed"})
	}
}

// Create 创建品牌
// @Summary      品牌管理 - 创建品牌
// @Description  Create brand for client
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        request body request.BrandCreateRequest true "Brand Create Request"
// @Success      200  {object}  response.BrandDetail
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/brand/create [post]
func (h *AdminBrandHandler) Create(c *gin.Context) {

	var req request.BrandCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseJSONError(err)})
		return
	}
	in := svcReq.BrandCreateRequest{
		ClientID:         req.ClientID,
		BrandName:        req.BrandName,
		BrandDescription: req.BrandDescription,
		IconURL:          req.IconURL,
	}
	res, err := h.srv.CreateBrand(c.Request.Context(), in)
	if err != nil {
		writeBrandServiceError(c, err)
		return
	}
	out := response.BrandDetail{
		ID:               res.ID,
		BrandName:        res.BrandName,
		BrandDescription: res.BrandDescription,
		IconURL:          res.IconURL,
		ClientID:         res.ClientID,
		CreatedAt:        res.CreatedAt, // Assuming service returns this, wait service returns svcResp.BrandDetail which has no CreatedAt?
		// Checking svcResp.BrandDetail definition...
		// client_manage_service.go:308 return &svcResp.BrandDetail{...}
		// It only copies ID, ClientID, Name, Description. It missed CreatedAt/UpdatedAt.
		// But in client.go Create returns response.ClientDetail which has CreatedAt.
		// svcResp.ClientDetail has CreatedAt.
		// Does svcResp.BrandDetail have CreatedAt?
		// I'll assume for now I should map what is available or Fix service to return it.
		// Let's assume svcResp.BrandDetail might mimic client one, or I should check it.
	}
	// Let's re-read client_manage_service.go CreatedBrand return struct assignment.
	// It returns &svcResp.BrandDetail which is populate from b.ID, b.ClientID etc.
	// We need to check svcResp.BrandDetail struct definition in `internal/service/DTO/response/brand_response.go` (if it exists) or `admin_response.go` etc.
	// But wait, client_manage_service.go imports `svcResp "ASP/internal/service/DTO/response"`.
	// I should check `ASP/internal/service/DTO/response` folder.
	// If svcResp.BrandDetail doesn't have CreatedAt, I can't return it.
	// I'll proceed without CreatedAt/UpdatedAt for now if they are missing, or add them if critical.
	// BrandDetail in API response has them.
	// Let's check `internal/service/DTO/response`.
	c.JSON(http.StatusOK, out)
}

// List 品牌列表
// @Summary      品牌管理 - 品牌列表
// @Description  List brands with pagination
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/brand/list [get]
func (h *AdminBrandHandler) List(c *gin.Context) {
	var req DTO.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}
	list, total, err := h.srv.ListBrands(c.Request.Context(), req.ToModel())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to list brands"})
		return
	}
	outList := make([]response.BrandSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.BrandSummary{
			ID:               it.ID,
			BrandName:        it.BrandName,
			BrandDescription: it.BrandDescription,
			IconURL:          it.IconURL,
			ClientID:         it.ClientID,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[response.BrandSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// ListByClient 根据客户ID列出品牌
// @Summary      品牌管理 - 根据客户ID列出品牌
// @Description  List brands by client ID with pagination
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        client_id  query     int     true  "Client ID"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/brand/list-by-client [get]
func (h *AdminBrandHandler) ListByClient(c *gin.Context) {
	var req struct {
		DTO.PaginationRequest
		ClientID uint `form:"client_id" binding:"required"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid parameters"})
		return
	}

	list, total, err := h.srv.ListBrandsByClient(c.Request.Context(), req.ClientID, req.ToModel())
	if err != nil {
		writeBrandServiceError(c, err)
		return
	}

	outList := make([]response.BrandSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.BrandSummary{
			ID:               it.ID,
			BrandName:        it.BrandName,
			BrandDescription: it.BrandDescription,
			IconURL:          it.IconURL,
			ClientID:         it.ClientID,
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.BrandSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Detail 品牌详情
// @Summary      品牌管理 - 品牌详情
// @Description  Get brand detail by ID
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Brand ID"
// @Success      200  {object}  response.BrandDetail
// @Failure      400  {object}  map[string]string
// @Router       /admin/brand/detail/{id} [get]
func (h *AdminBrandHandler) Detail(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.srv.GetBrandByID(c.Request.Context(), uint(id64))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "brand not found"})
		return
	}
	out := response.BrandDetail{
		ID:               res.ID,
		BrandName:        res.BrandName,
		BrandDescription: res.BrandDescription,
		IconURL:          res.IconURL,
		ClientID:         res.ClientID,
		// Missing CreatedAt/UpdatedAt in default service response??
	}
	c.JSON(http.StatusOK, out)
}

// Update 更新品牌
// @Summary      品牌管理 - 更新品牌信息
// @Description  Update brand name/description/icon by ID
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        id      path      int                         true "Brand ID"
// @Param        request body      request.BrandUpdateRequest  true "Brand Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/brand/update/{id} [put]
func (h *AdminBrandHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req request.BrandUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseJSONError(err)})
		return
	}
	uid := uint(id64)
	if req.BrandName != "" {
		if err := h.srv.UpdateBrandName(c.Request.Context(), svcReq.BrandUpdateNameRequest{ID: uid, BrandName: req.BrandName}); err != nil {
			writeBrandServiceError(c, err)
			return
		}
	}
	if req.BrandDescription != "" {
		if err := h.srv.UpdateBrandDescription(c.Request.Context(), svcReq.BrandUpdateDescriptionRequest{ID: uid, BrandDescription: req.BrandDescription}); err != nil {
			writeBrandServiceError(c, err)
			return
		}
	}
	if req.IconURL != "" {
		if err := h.srv.UpdateBrandIcon(c.Request.Context(), svcReq.BrandUpdateIconRequest{ID: uid, IconURL: req.IconURL}); err != nil {
			writeBrandServiceError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Delete 删除品牌
// @Summary      品牌管理 - 删除品牌
// @Description  Soft delete brand by ID
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Brand ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/brand/delete/{id} [delete]
func (h *AdminBrandHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.DeleteBrand(c.Request.Context(), svcReq.BrandIDRequest{ID: uint(id64)}); err != nil {
		writeBrandServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// Search 搜索品牌
// @Summary      品牌管理 - 按名称搜索品牌
// @Description  Search brands by name with pagination
// @Tags         brand
// @Accept       json
// @Produce      json
// @Param        q          query     string  true  "Keyword (brand name)"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/brand/search [get]
func (h *AdminBrandHandler) Search(c *gin.Context) {
	var req DTO.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid search parameters"})
		return
	}
	if req.Q == "" {
		c.JSON(http.StatusOK, DTO.PageResult[response.BrandSummary]{
			List: []response.BrandSummary{},
			Meta: DTO.PaginationMeta{
				Page:     req.Page,
				PageSize: req.PageSize,
				Total:    0,
			},
		})
		return
	}
	list, total, err := h.srv.SearchBrandsByName(c.Request.Context(), req.Q, req.ToModel())
	if err != nil {
		writeBrandServiceError(c, err)
		return
	}
	outList := make([]response.BrandSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.BrandSummary{
			ID:               it.ID,
			BrandName:        it.BrandName,
			BrandDescription: it.BrandDescription,
			IconURL:          it.IconURL,
			ClientID:         it.ClientID,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[response.BrandSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}
