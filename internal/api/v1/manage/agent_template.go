package manage

import (
	commonDTO "ASP/internal/api/v1/DTO/common"
	DTO "ASP/internal/api/v1/DTO/manage"
	"ASP/internal/service/manage"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AgentTemplateHandler struct {
	service manage.AgentTemplateService
}

func NewAgentTemplateHandler(service manage.AgentTemplateService) *AgentTemplateHandler {
	return &AgentTemplateHandler{service: service}
}

// Detail
// @Summary 获取智能体模板详情
// @Description Get agent template details
// @Tags manage-agent-template
// @Param id path string true "Template ID"
// @Success 200 {object} DTO.AgentTemplateResp
// @Failure 404 {object} map[string]string
// @Router /manage/agent-template/detail/{id} [get]
func (h *AgentTemplateHandler) Detail(c *gin.Context) {
	id := c.Param("id")
	res, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		if err == manage.ErrTemplateNotFound {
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
// @Tags manage-agent-template
// @Param q query string false "Search keyword"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param sort query string false "Sort field"
// @Param desc query bool false "Sort descending"
// @Success 200 {object} commonDTO.PageResult[DTO.AgentTemplateResp]
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /manage/agent-template/list [get]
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
