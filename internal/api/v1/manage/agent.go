package manage

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/service/manage"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ClientAgentHandler struct {
	service manage.ClientAgentService
}

func NewClientAgentHandler(service manage.ClientAgentService) *ClientAgentHandler {
	return &ClientAgentHandler{service: service}
}

// List 列出/搜索 Agent
// @Summary      Agent管理 - 列出/搜索 Agent
// @Description  List agents created by client with optional search
// @Tags         client-agent
// @Accept       json
// @Produce      json
// @Param        q          query     string  false "Search keyword (agent name)"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Param        sort       query     string  false "Sort field"
// @Param        desc       query     bool    false "Sort desc"
// @Success      200        {object}  DTO.PageResult[response.ClientAgentDetail]
// @Failure      400        {object}  map[string]string
// @Router       /manage/agent/list [get]
func (h *ClientAgentHandler) List(c *gin.Context) {
	var req DTO.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	list, total, err := h.service.List(c.Request.Context(), userID.(uint), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.ClientAgentDetail]{
		List: list,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Create 创建 Agent
// @Summary      Agent管理 - 创建 Agent
// @Description  Create a new agent (only name, prompt, voice)
// @Tags         client-agent
// @Accept       json
// @Produce      json
// @Param        request body request.ClientAgentCreateRequest true "Create Request"
// @Success      200  {object}  response.ClientAgentDetail
// @Failure      400  {object}  map[string]string
// @Router       /manage/agent/create [post]
func (h *ClientAgentHandler) Create(c *gin.Context) {
	var req request.ClientAgentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	res, err := h.service.Create(c.Request.Context(), userID.(uint), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// Update 更新 Agent
// @Summary      Agent管理 - 更新 Agent
// @Description  Update agent (name, prompt, voice)
// @Tags         client-agent
// @Accept       json
// @Produce      json
// @Param        id      path      string                         true "Agent ID"
// @Param        request body      request.ClientAgentUpdateRequest true "Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /manage/agent/update/{id} [put]
func (h *ClientAgentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}

	var req request.ClientAgentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")
	if err := h.service.Update(c.Request.Context(), userID.(uint), id, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Delete 删除 Agent
// @Summary      Agent管理 - 删除 Agent
// @Description  Delete agent by ID
// @Tags         client-agent
// @Accept       json
// @Produce      json
// @Param        id   path      string  true "Agent ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /manage/agent/delete/{id} [delete]
func (h *ClientAgentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}

	userID, _ := c.Get("userID")
	if err := h.service.Delete(c.Request.Context(), userID.(uint), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}
