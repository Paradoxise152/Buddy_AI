package admin

import (
	DTO "ASP/internal/api/v1/DTO/admin"
	commonDTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/service/admin"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AgentTemplateHandler struct {
	service admin.AgentTemplateService
}

func NewAgentTemplateHandler(service admin.AgentTemplateService) *AgentTemplateHandler {
	return &AgentTemplateHandler{service: service}
}

// Create
// @Summary 创建智能体模板
// @Description Create a new agent template
// @Tags admin-agent-template
// @Accept json
// @Produce json
// @Param body body DTO.AgentTemplateCreateReq true "Template Info"
// @Success 200 {object} DTO.AgentTemplateResp
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/agent-template/create [post]
// @Router /admin/agent-template/create [post]
func (h *AgentTemplateHandler) Create(c *gin.Context) {
	var req DTO.AgentTemplateCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid parameters: " + err.Error()})
		return
	}
	res, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// Update
// @Summary 更新智能体模板
// @Description Update an existing agent template
// @Tags admin-agent-template
// @Accept json
// @Produce json
// @Param id path string true "Template ID"
// @Param body body DTO.AgentTemplateUpdateReq true "Template Info"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/agent-template/update/{id} [put]
func (h *AgentTemplateHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req DTO.AgentTemplateUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid parameters: " + err.Error()})
		return
	}
	if err := h.service.Update(c.Request.Context(), id, req); err != nil {
		if err == admin.ErrTemplateNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

// Delete
// @Summary 删除智能体模板
// @Description Delete an agent template
// @Tags admin-agent-template
// @Param id path string true "Template ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/agent-template/delete/{id} [delete]
func (h *AgentTemplateHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success"})
}

// Detail
// @Summary 获取智能体模板详情
// @Description Get agent template details
// @Tags admin-agent-template
// @Param id path string true "Template ID"
// @Success 200 {object} DTO.AgentTemplateResp
// @Failure 404 {object} map[string]string
// @Router /admin/agent-template/detail/{id} [get]
func (h *AgentTemplateHandler) Detail(c *gin.Context) {
	id := c.Param("id")
	res, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		if err == admin.ErrTemplateNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// List
// @Summary 搜索/列出智能体模板
// @Description List agent templates with pagination and search
// @Tags admin-agent-template
// @Param q query string false "Search keyword"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param sort query string false "Sort field"
// @Param desc query bool false "Sort descending"
// @Success 200 {object} commonDTO.PageResult[DTO.AgentTemplateResp]
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/agent-template/list [get]
func (h *AgentTemplateHandler) List(c *gin.Context) {
	var req commonDTO.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid parameters: " + err.Error()})
		return
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}

	list, total, err := h.service.List(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, commonDTO.PageResult[DTO.AgentTemplateResp]{
		List: list,
		Meta: commonDTO.PaginationMeta{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}
