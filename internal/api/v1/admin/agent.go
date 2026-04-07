package admin

import (
	adminDTO "ASP/internal/api/v1/DTO/admin"
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	svcReq "ASP/internal/service/DTO/request"
	"ASP/internal/service/manage"
	"ASP/internal/service/xiaozhi"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminAgentHandler struct {
	srv xiaozhi.AgentManageService
}

func NewAdminAgentHandler(srv xiaozhi.AgentManageService) *AdminAgentHandler {
	return &AdminAgentHandler{srv: srv}
}

// Create 创建智能体
// @Summary      智能体管理 - 创建智能体
// @Description  Create agent
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        request body request.AgentCreateRequest true "Agent Create Request"
// @Success      200  {object}  response.AgentDetail
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /admin/agent/create [post]
func (h *AdminAgentHandler) Create(c *gin.Context) {

	var req request.AgentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get Creator ID from context (assuming set by middleware)
	// If not available, use 0 or handle error. Here assuming 0 is fine or checked later.
	// In admin handler, usually we might use admin ID or just 0 if it's system created.
	// But AiAgent has Creator field.
	// Let's assume we can get it from "userID" or similar in context if it was a normal user,
	// but for admin, maybe we just set it to 0 or some admin ID.
	// For now, let's leave it 0 if not found.

	in := svcReq.AgentCreateRequest{
		AgentCode:       req.AgentCode,
		AgentName:       req.AgentName,
		AsrModelID:      req.AsrModelID,
		VadModelID:      req.VadModelID,
		LlmModelID:      req.LlmModelID,
		VllmModelID:     req.VllmModelID,
		TtsModelID:      req.TtsModelID,
		TtsVoiceID:      req.TtsVoiceID,
		MemModelID:      req.MemModelID,
		IntentModelID:   req.IntentModelID,
		SystemPrompt:    req.SystemPrompt,
		SummaryMemory:   req.SummaryMemory,
		ChatHistoryConf: req.ChatHistoryConf,
		LangCode:        req.LangCode,
		Language:        req.Language,
		Sort:            req.Sort,
		Extra:           req.Extra,
		AvatarURL:       req.AvatarURL,
		Emotion:         req.Emotion,
		Creator:         0, // Todo: get from context if needed
	}

	res, err := h.srv.CreateAgent(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out := response.AgentDetail{
		ID:              res.ID,
		UserID:          res.UserID,
		AgentCode:       res.AgentCode,
		AgentName:       res.AgentName,
		AsrModelID:      res.AsrModelID,
		VadModelID:      res.VadModelID,
		LlmModelID:      res.LlmModelID,
		VllmModelID:     res.VllmModelID,
		TtsModelID:      res.TtsModelID,
		TtsVoiceID:      res.TtsVoiceID,
		MemModelID:      res.MemModelID,
		IntentModelID:   res.IntentModelID,
		SystemPrompt:    res.SystemPrompt,
		SummaryMemory:   res.SummaryMemory,
		ChatHistoryConf: res.ChatHistoryConf,
		LangCode:        res.LangCode,
		Language:        res.Language,
		Sort:            res.Sort,
		Creator:         res.Creator,
		CreatedAt:       res.CreatedAt,
		Updater:         res.Updater,
		UpdatedAt:       res.UpdatedAt,
		Extra:           res.Extra,
		AvatarURL:       res.AvatarURL,
		Emotion:         res.Emotion,
	}
	c.JSON(http.StatusOK, out)
}

// Detail 智能体详情
// @Summary      智能体管理 - 智能体详情
// @Description  Get agent detail by ID
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        id   path      string  true "Agent ID"
// @Success      200  {object}  response.AgentDetail
// @Failure      400  {object}  map[string]string
// @Router       /admin/agent/detail/{id} [get]
func (h *AdminAgentHandler) Detail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	res, err := h.srv.GetAgentByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, manage.ErrAgentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out := response.AgentDetail{
		ID:              res.ID,
		UserID:          res.UserID,
		AgentCode:       res.AgentCode,
		AgentName:       res.AgentName,
		AsrModelID:      res.AsrModelID,
		VadModelID:      res.VadModelID,
		LlmModelID:      res.LlmModelID,
		VllmModelID:     res.VllmModelID,
		TtsModelID:      res.TtsModelID,
		TtsVoiceID:      res.TtsVoiceID,
		MemModelID:      res.MemModelID,
		IntentModelID:   res.IntentModelID,
		SystemPrompt:    res.SystemPrompt,
		SummaryMemory:   res.SummaryMemory,
		ChatHistoryConf: res.ChatHistoryConf,
		LangCode:        res.LangCode,
		Language:        res.Language,
		Sort:            res.Sort,
		Creator:         res.Creator,
		CreatedAt:       res.CreatedAt,
		Updater:         res.Updater,
		UpdatedAt:       res.UpdatedAt,
		Extra:           res.Extra,
		AvatarURL:       res.AvatarURL,
		Emotion:         res.Emotion,
		Manufacturer:    (*response.ManufacturerInfo)(res.Manufacturer),
		VoiceInfo:       (*response.VoiceInfo)(res.VoiceInfo),
	}
	c.JSON(http.StatusOK, out)
}

// List 智能体列表
// @Summary      智能体管理 - 智能体列表
// @Description  List agents with pagination
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Param        sort       query     string  false "Sort field"
// @Param        desc       query     bool    false "Sort desc"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/agent/list [get]
func (h *AdminAgentHandler) List(c *gin.Context) {
	var req DTO.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.ListAgents(c.Request.Context(), req.ToModel())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	outList := make([]response.AgentSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.AgentSummary{
			ID:        it.ID,
			AgentName: it.AgentName,
			AgentCode: it.AgentCode,
			LangCode:  it.LangCode,
			Language:  it.Language,
			AvatarURL: it.AvatarURL,
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.AgentSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Search 搜索智能体
// @Summary      智能体管理 - 按名称搜索智能体
// @Description  Search agents by name with pagination
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        q          query     string  true  "Keyword (agent name)"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/agent/search [get]
func (h *AdminAgentHandler) Search(c *gin.Context) {
	var req DTO.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.SearchAgentsByName(c.Request.Context(), req.Q, req.ToModel())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	outList := make([]response.AgentSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.AgentSummary{
			ID:        it.ID,
			AgentName: it.AgentName,
			AgentCode: it.AgentCode,
			LangCode:  it.LangCode,
			Language:  it.Language,
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.AgentSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// ListByClient 根据客户ID列出智能体
// @Summary      智能体管理 - 根据客户列出智能体
// @Description  List agents by client ID with pagination
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        client_id  path      int     true "Client ID"
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  DTO.PageResult[response.AgentSummary]
// @Failure      400        {object}  map[string]string
// @Router       /admin/agent/list/client/{client_id} [get]
func (h *AdminAgentHandler) ListByClient(c *gin.Context) {
	idStr := c.Param("client_id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client_id"})
		return
	}

	var req DTO.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.ListAgentsByClient(c.Request.Context(), uint(id64), req.ToModel())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	outList := make([]response.AgentSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, response.AgentSummary{
			ID:        it.ID,
			AgentName: it.AgentName,
			AgentCode: it.AgentCode,
			LangCode:  it.LangCode,
			Language:  it.Language,
			AvatarURL: it.AvatarURL,
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.AgentSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Update 更新智能体
// @Summary      智能体管理 - 更新智能体信息
// @Description  Update agent info by ID
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        id      path      string                      true "Agent ID"
// @Param        request body      request.AgentUpdateRequest  true "Agent Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/agent/update/{id} [put]
func (h *AdminAgentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req request.AgentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	in := svcReq.AgentUpdateRequest{
		ID:              id,
		AgentCode:       req.AgentCode,
		AgentName:       req.AgentName,
		AsrModelID:      req.AsrModelID,
		VadModelID:      req.VadModelID,
		LlmModelID:      req.LlmModelID,
		VllmModelID:     req.VllmModelID,
		TtsModelID:      req.TtsModelID,
		TtsVoiceID:      req.TtsVoiceID,
		MemModelID:      req.MemModelID,
		IntentModelID:   req.IntentModelID,
		SystemPrompt:    req.SystemPrompt,
		SummaryMemory:   req.SummaryMemory,
		ChatHistoryConf: req.ChatHistoryConf,
		LangCode:        req.LangCode,
		Language:        req.Language,
		Sort:            req.Sort,
		Extra:           req.Extra,
		AvatarURL:       req.AvatarURL,
		Emotion:         req.Emotion,
		Updater:         0, // Todo: get from context
	}

	if err := h.srv.UpdateAgent(c.Request.Context(), in); err != nil {
		if errors.Is(err, manage.ErrAgentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// Delete 删除智能体
// @Summary      智能体管理 - 删除智能体
// @Description  Delete agent by ID
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        id   path      string  true "Agent ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/agent/delete/{id} [delete]
func (h *AdminAgentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.srv.DeleteAgent(c.Request.Context(), id); err != nil {
		if errors.Is(err, manage.ErrAgentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// ListAudit 审核列表
// @Summary      智能体管理 - 审核列表
// @Description  List agents by audit status
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        page          query     int     false "Page index"
// @Param        page_size     query     int     false "Page size"
// @Param        audit_status  query     int     false "Audit Status (1:Pending, 2:Approved, 3:Rejected)"
// @Param        q             query     string  false "Keyword"
// @Success      200           {object}  DTO.PageResult[response.AgentDetail]
// @Failure      400           {object}  map[string]string
// @Router       /admin/agent/audit/list [get]
func (h *AdminAgentHandler) ListAudit(c *gin.Context) {
	var req adminDTO.ListAgentAuditRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list, total, err := h.srv.ListAgentsByAuditStatus(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert svcResp.AgentDetail to response.AgentDetail
	// They are likely identical structure but different types.
	// Let's check imports. response is ASP/internal/api/v1/DTO/response
	// svcResp is ASP/internal/service/DTO/response
	// In Create/Detail handlers, manual mapping is done.
	// I should do manual mapping here too.

	outList := make([]response.AgentDetail, 0, len(list))
	for _, res := range list {
		outList = append(outList, response.AgentDetail{
			ID:              res.ID,
			UserID:          res.UserID,
			AgentCode:       res.AgentCode,
			AgentName:       res.AgentName,
			AsrModelID:      res.AsrModelID,
			VadModelID:      res.VadModelID,
			LlmModelID:      res.LlmModelID,
			VllmModelID:     res.VllmModelID,
			TtsModelID:      res.TtsModelID,
			TtsVoiceID:      res.TtsVoiceID,
			MemModelID:      res.MemModelID,
			IntentModelID:   res.IntentModelID,
			SystemPrompt:    res.SystemPrompt,
			SummaryMemory:   res.SummaryMemory,
			ChatHistoryConf: res.ChatHistoryConf,
			LangCode:        res.LangCode,
			Language:        res.Language,
			Sort:            res.Sort,
			Creator:         res.Creator,
			CreatedAt:       res.CreatedAt,
			Updater:         res.Updater,
			UpdatedAt:       res.UpdatedAt,
			Extra:           res.Extra,
			Emotion:         res.Emotion,
			AvatarURL:       res.AvatarURL,
			AuditStatus:     res.AuditStatus,
			Manufacturer:    (*response.ManufacturerInfo)(res.Manufacturer),
			VoiceInfo:       (*response.VoiceInfo)(res.VoiceInfo),
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[response.AgentDetail]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	})
}

// Approve 审核通过
// @Summary      智能体管理 - 审核通过
// @Description  Approve agent
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        id   path      string  true "Agent ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/agent/audit/{id}/approve [post]
func (h *AdminAgentHandler) Approve(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.ApproveAgent(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "approved"})
}

// Reject 审核拒绝
// @Summary      智能体管理 - 审核拒绝
// @Description  Reject agent
// @Tags         agent
// @Accept       json
// @Produce      json
// @Param        id   path      string  true "Agent ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/agent/audit/{id}/reject [post]
func (h *AdminAgentHandler) Reject(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.srv.RejectAgent(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "rejected"})
}
