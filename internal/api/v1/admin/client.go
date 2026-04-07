package admin

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	svcReq "ASP/internal/service/DTO/request"
	"ASP/internal/service/manage"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminClientHandler struct {
	srv manage.ClientManageService
}

func NewAdminClientHandler(srv manage.ClientManageService) *AdminClientHandler {
	return &AdminClientHandler{srv: srv}
}

// Create 创建Client
// @Summary      客户管理 - 创建客户
// @Description  Create client with username, email, password and default benefit
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        request body request.ClientCreateRequest true "Client Create Request"
// @Success      200  {object}  response.ClientDetail
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/client/create [post]
func (h *AdminClientHandler) Create(c *gin.Context) {

	var req request.ClientCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	in := svcReq.ClientCreateRequest{
		ClientUsername: req.ClientUsername,
		ClientEmail:    req.ClientEmail,
		PlainPassword:  req.PlainPassword,
		XiaozhiUserID:  req.XiaozhiUserID,
	}
	res, err := h.srv.CreateClient(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if res == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "service returned nil response"})
		return
	}
	out := response.ClientDetail{
		ID:             res.ID,
		ClientUsername: res.ClientUsername,
		ClientEmail:    res.ClientEmail,
		Status:         res.Status,
		XiaozhiUserID:  res.XiaozhiUserID,
		DeviceCount:    res.DeviceCount,
		CreatedAt:      res.CreatedAt,
		UpdatedAt:      res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// Update 更新Client
// @Summary      客户管理 - 更新客户信息
// @Description  Update client username/email/password/benefit/membership by ID
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        id      path      int                         true "Client ID"
// @Param        request body      request.ClientUpdateRequest  true "Client Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/client/update/{id} [put]
func (h *AdminClientHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req request.ClientUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	uid := uint(id64)
	if req.ClientUsername != "" {
		if err := h.srv.UpdateClientName(c.Request.Context(), svcReq.ClientUpdateNameRequest{ID: uid, ClientUsername: req.ClientUsername}); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if req.ClientEmail != "" {
		if err := h.srv.UpdateClientEmail(c.Request.Context(), svcReq.ClientUpdateEmailRequest{ID: uid, ClientEmail: req.ClientEmail}); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if req.NewPassword != "" {
		if err := h.srv.UpdateClientPassword(c.Request.Context(), svcReq.ClientUpdatePasswordRequest{ID: uid, NewPassword: req.NewPassword}); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Delete 删除Client
// @Summary      客户管理 - 删除客户
// @Description  Soft delete client by ID
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/client/delete/{id} [delete]
func (h *AdminClientHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.DeleteClient(c.Request.Context(), svcReq.ClientIDRequest{ID: uint(id64)}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// List 客户列表
// @Summary      客户管理 - 客户列表
// @Description  List clients with pagination
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Param        sort       query     string  false "Sort field"
// @Param        desc       query     bool    false "Sort desc"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/client/list [get]
func (h *AdminClientHandler) List(c *gin.Context) {
	var req DTO.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	list, total, err := h.srv.ListClients(c.Request.Context(), req.ToModel())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	outList := make([]response.ClientSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.ClientSummary{
			ID:             it.ID,
			ClientUsername: it.ClientUsername,
			ClientEmail:    it.ClientEmail,
			Status:         it.Status,

			DeviceCount: it.DeviceCount,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[response.ClientSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Detail 客户详情
// @Summary      客户管理 - 客户详情
// @Description  Get client detail by ID
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client ID"
// @Success      200  {object}  response.ClientDetail
// @Failure      400  {object}  map[string]string
// @Router       /admin/client/detail/{id} [get]
func (h *AdminClientHandler) Detail(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.srv.GetClientByID(c.Request.Context(), uint(id64))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out := response.ClientDetail{
		ID:             res.ID,
		ClientUsername: res.ClientUsername,
		ClientEmail:    res.ClientEmail,
		Status:         res.Status,

		DeviceCount: res.DeviceCount,
		CreatedAt:   res.CreatedAt,
		UpdatedAt:   res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// Enable 启用客户
// @Summary      客户管理 - 启用客户
// @Description  Enable client by ID
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/client/enable/{id} [post]
func (h *AdminClientHandler) Enable(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.EnableClient(c.Request.Context(), svcReq.ClientIDRequest{ID: uint(id64)}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "enabled"})
}

// Disable 禁用客户
// @Summary      客户管理 - 禁用客户
// @Description  Disable client by ID
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/client/disable/{id} [post]
func (h *AdminClientHandler) Disable(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.DisableClient(c.Request.Context(), svcReq.ClientIDRequest{ID: uint(id64)}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "disabled"})
}

// Search 搜索客户
// @Summary      客户管理 - 按名称搜索客户
// @Description  Search clients by name with pagination
// @Tags         client
// @Accept       json
// @Produce      json
// @Param        q          query     string  true  "Keyword (client name)"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Param        sort       query     string  false "Sort field"
// @Param        desc       query     bool    false "Sort desc"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/client/search [get]
func (h *AdminClientHandler) Search(c *gin.Context) {
	var req DTO.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Q == "" {
		c.JSON(http.StatusOK, DTO.PageResult[response.ClientSummary]{
			List: []response.ClientSummary{},
			Meta: DTO.PaginationMeta{
				Page:     req.Page,
				PageSize: req.PageSize,
				Total:    0,
			},
		})
		return
	}
	list, total, err := h.srv.SearchClientsByName(c.Request.Context(), req.Q, req.ToModel())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	outList := make([]response.ClientSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.ClientSummary{
			ID:             it.ID,
			ClientUsername: it.ClientUsername,
			ClientEmail:    it.ClientEmail,
			Status:         it.Status,
			DeviceCount:    it.DeviceCount,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[response.ClientSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}
