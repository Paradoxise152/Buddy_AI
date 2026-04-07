package admin

import (
	DTO "ASP/internal/api/v1/DTO/common"
	apiReq "ASP/internal/api/v1/DTO/request"
	apiResp "ASP/internal/api/v1/DTO/response"
	svcReq "ASP/internal/service/DTO/request"
	"ASP/internal/service/manage"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminBenefitHandler struct {
	svc manage.BenefitService
}

func NewAdminBenefitHandler(svc manage.BenefitService) *AdminBenefitHandler {
	return &AdminBenefitHandler{svc: svc}
}

func parseBenefitJSONError(err error) string {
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

func mapBenefitError(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	switch {
	case errors.Is(err, manage.ErrInvalidID):
		return http.StatusBadRequest, "invalid id"
	case errors.Is(err, manage.ErrEmptyBenefitName):
		return http.StatusBadRequest, "benefit name cannot be empty"
	case errors.Is(err, manage.ErrInvalidBenefitQuota):
		return http.StatusBadRequest, "invalid benefit quota"
	case errors.Is(err, manage.ErrInvalidBenefitPrice):
		return http.StatusBadRequest, "invalid benefit price"
	case errors.Is(err, manage.ErrInvalidBenefitValidDays):
		return http.StatusBadRequest, "invalid benefit valid days"
	case errors.Is(err, manage.ErrInvalidPageParam):
		return http.StatusBadRequest, "invalid pagination parameters"
	case errors.Is(err, manage.ErrClientBenefitNotFound):
		return http.StatusNotFound, "client benefit not found"
	case errors.Is(err, manage.ErrUserBenefitNotFound):
		return http.StatusNotFound, "user benefit not found"
	case errors.Is(err, manage.ErrPermissionDenied):
		return http.StatusForbidden, "permission denied to operate benefits"
	case errors.Is(err, manage.ErrDatabaseError):
		return http.StatusInternalServerError, "database error while operating benefits"
	default:
		return http.StatusBadRequest, "operation failed"
	}
}

// CreateClientBenefit 创建客户权益
// @Summary      权益管理 - 创建客户权益
// @Description  Create client benefit template
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        request body      apiReq.ClientBenefitCreateRequest true "Client Benefit Create Request"
// @Success      200     {object}  apiResp.ClientBenefitDetail
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Router       /admin/client-benefit/create [post]
func (h *AdminBenefitHandler) CreateClientBenefit(c *gin.Context) {

	var req apiReq.ClientBenefitCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseBenefitJSONError(err)})
		return
	}
	in := svcReq.ClientBenefitCreateRequest{
		BenefitName:        req.BenefitName,
		BenefitDescription: req.BenefitDescription,
		BenefitQuota:       req.BenefitQuota,
		BenefitPrice:       req.BenefitPrice,
		Enabled:            req.Enabled,
	}
	res, err := h.svc.CreateClientBenefit(c.Request.Context(), in)
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	if res == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "service returned nil response"})
		return
	}
	out := apiResp.ClientBenefitDetail{
		ID:                 res.ID,
		BenefitName:        res.BenefitName,
		BenefitDescription: res.BenefitDescription,
		BenefitQuota:       res.BenefitQuota,
		BenefitPrice:       res.BenefitPrice,
		Enabled:            res.Enabled,
		CreatedAt:          res.CreatedAt,
		UpdatedAt:          res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// ClientBenefitDetail 客户权益详情
// @Summary      权益管理 - 客户权益详情
// @Description  Get client benefit detail by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client Benefit ID"
// @Success      200  {object}  apiResp.ClientBenefitDetail
// @Failure      400  {object}  map[string]string
// @Router       /admin/client-benefit/detail/{id} [get]
func (h *AdminBenefitHandler) ClientBenefitDetail(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetClientBenefitByID(c.Request.Context(), uint(id64))
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	if res == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "service returned nil response"})
		return
	}
	out := apiResp.ClientBenefitDetail{
		ID:                 res.ID,
		BenefitName:        res.BenefitName,
		BenefitDescription: res.BenefitDescription,
		BenefitQuota:       res.BenefitQuota,
		BenefitPrice:       res.BenefitPrice,
		Enabled:            res.Enabled,
		CreatedAt:          res.CreatedAt,
		UpdatedAt:          res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// ClientBenefitList 客户权益列表
// @Summary      权益管理 - 客户权益列表
// @Description  List client benefits with pagination
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/client-benefit/list [get]
func (h *AdminBenefitHandler) ClientBenefitList(c *gin.Context) {
	var pageReq DTO.PaginationRequest
	if err := c.ShouldBindQuery(&pageReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}
	list, total, err := h.svc.ListClientBenefits(c.Request.Context(), pageReq.ToModel())
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	outList := make([]apiResp.ClientBenefitSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, apiResp.ClientBenefitSummary{
			ID:                 it.ID,
			BenefitName:        it.BenefitName,
			BenefitDescription: it.BenefitDescription,
			BenefitQuota:       it.BenefitQuota,
			BenefitPrice:       it.BenefitPrice,
			Enabled:            it.Enabled,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[apiResp.ClientBenefitSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     pageReq.Page,
			PageSize: pageReq.PageSize,
			Total:    total,
		},
	})
}

// UpdateClientBenefit 更新客户权益
// @Summary      权益管理 - 更新客户权益
// @Description  Update client benefit fields by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id      path      int                             true "Client Benefit ID"
// @Param        request body      apiReq.ClientBenefitUpdateRequest true "Client Benefit Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/client-benefit/update/{id} [put]
func (h *AdminBenefitHandler) UpdateClientBenefit(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req apiReq.ClientBenefitUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseBenefitJSONError(err)})
		return
	}
	id := uint(id64)
	if req.BenefitName != "" {
		if err := h.svc.UpdateClientBenefitName(c.Request.Context(), svcReq.ClientBenefitUpdateNameRequest{ID: id, BenefitName: req.BenefitName}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitDescription != "" {
		if err := h.svc.UpdateClientBenefitDescription(c.Request.Context(), svcReq.ClientBenefitUpdateDescriptionRequest{ID: id, BenefitDescription: req.BenefitDescription}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitQuota != 0 {
		if err := h.svc.UpdateClientBenefitQuota(c.Request.Context(), svcReq.ClientBenefitUpdateQuotaRequest{ID: id, BenefitQuota: req.BenefitQuota}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitPrice != 0 {
		if err := h.svc.UpdateClientBenefitPrice(c.Request.Context(), svcReq.ClientBenefitUpdatePriceRequest{ID: id, BenefitPrice: req.BenefitPrice}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.Enabled != nil {
		var errOp error
		if *req.Enabled {
			errOp = h.svc.EnableClientBenefit(c.Request.Context(), svcReq.ClientBenefitIDRequest{ID: id})
		} else {
			errOp = h.svc.DisableClientBenefit(c.Request.Context(), svcReq.ClientBenefitIDRequest{ID: id})
		}
		if errOp != nil {
			status, msg := mapBenefitError(errOp)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// DeleteClientBenefit 删除客户权益
// @Summary      权益管理 - 删除客户权益
// @Description  Soft delete client benefit by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Client Benefit ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/client-benefit/delete/{id} [delete]
func (h *AdminBenefitHandler) DeleteClientBenefit(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteClientBenefit(c.Request.Context(), svcReq.ClientBenefitIDRequest{ID: uint(id64)}); err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// CreateUserBenefit 创建用户权益
// @Summary      权益管理 - 创建用户权益
// @Description  Create user benefit template
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        request body      apiReq.UserBenefitCreateRequest true "User Benefit Create Request"
// @Success      200     {object}  apiResp.UserBenefitDetail
// @Failure      400     {object}  map[string]string
// @Failure      500     {object}  map[string]string
// @Router       /admin/user-benefit/create [post]
func (h *AdminBenefitHandler) CreateUserBenefit(c *gin.Context) {
	var req apiReq.UserBenefitCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseBenefitJSONError(err)})
		return
	}
	in := svcReq.UserBenefitCreateRequest{
		BenefitName:        req.BenefitName,
		BenefitDescription: req.BenefitDescription,
		BenefitValidDays:   req.BenefitValidDays,
		BenefitQuota:       req.BenefitQuota,
		BenefitPrice:       req.BenefitPrice,
		Enabled:            req.Enabled,
	}
	res, err := h.svc.CreateUserBenefit(c.Request.Context(), in)
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	out := apiResp.UserBenefitDetail{
		ID:                 res.ID,
		BenefitName:        res.BenefitName,
		BenefitDescription: res.BenefitDescription,
		BenefitValidDays:   res.BenefitValidDays,
		BenefitQuota:       res.BenefitQuota,
		BenefitPrice:       res.BenefitPrice,
		Enabled:            res.Enabled,
		CreatedAt:          res.CreatedAt,
		UpdatedAt:          res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// UserBenefitDetail 用户权益详情
// @Summary      权益管理 - 用户权益详情
// @Description  Get user benefit detail by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "User Benefit ID"
// @Success      200  {object}  apiResp.UserBenefitDetail
// @Failure      400  {object}  map[string]string
// @Router       /admin/user-benefit/detail/{id} [get]
func (h *AdminBenefitHandler) UserBenefitDetail(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	res, err := h.svc.GetUserBenefitByID(c.Request.Context(), uint(id64))
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	if res == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "service returned nil response"})
		return
	}
	out := apiResp.UserBenefitDetail{
		ID:                 res.ID,
		BenefitName:        res.BenefitName,
		BenefitDescription: res.BenefitDescription,
		BenefitValidDays:   res.BenefitValidDays,
		BenefitQuota:       res.BenefitQuota,
		BenefitPrice:       res.BenefitPrice,
		Enabled:            res.Enabled,
		CreatedAt:          res.CreatedAt,
		UpdatedAt:          res.UpdatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// UserBenefitList 用户权益列表
// @Summary      权益管理 - 用户权益列表
// @Description  List user benefits with pagination
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        page       query     int     false "Page index (start from 1)"
// @Param        page_size  query     int     false "Page size (1-100)"
// @Success      200        {object}  map[string]interface{}
// @Failure      400        {object}  map[string]string
// @Router       /admin/user-benefit/list [get]
func (h *AdminBenefitHandler) UserBenefitList(c *gin.Context) {
	var pageReq DTO.PaginationRequest
	if err := c.ShouldBindQuery(&pageReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}
	list, total, err := h.svc.ListUserBenefits(c.Request.Context(), pageReq.ToModel())
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	outList := make([]apiResp.UserBenefitSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, apiResp.UserBenefitSummary{
			ID:                 it.ID,
			BenefitName:        it.BenefitName,
			BenefitDescription: it.BenefitDescription,
			BenefitValidDays:   it.BenefitValidDays,
			BenefitQuota:       it.BenefitQuota,
			BenefitPrice:       it.BenefitPrice,
			Enabled:            it.Enabled,
		})
	}
	c.JSON(http.StatusOK, DTO.PageResult[apiResp.UserBenefitSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     pageReq.Page,
			PageSize: pageReq.PageSize,
			Total:    total,
		},
	})
}

// UpdateUserBenefit 更新用户权益
// @Summary      权益管理 - 更新用户权益
// @Description  Update user benefit fields by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id      path      int                           true "User Benefit ID"
// @Param        request body      apiReq.UserBenefitUpdateRequest true "User Benefit Update Request"
// @Success      200     {object}  map[string]string
// @Failure      400     {object}  map[string]string
// @Router       /admin/user-benefit/update/{id} [put]
func (h *AdminBenefitHandler) UpdateUserBenefit(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req apiReq.UserBenefitUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseBenefitJSONError(err)})
		return
	}
	id := uint(id64)
	if req.BenefitName != "" {
		if err := h.svc.UpdateUserBenefitName(c.Request.Context(), svcReq.UserBenefitUpdateNameRequest{ID: id, BenefitName: req.BenefitName}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitDescription != "" {
		if err := h.svc.UpdateUserBenefitDescription(c.Request.Context(), svcReq.UserBenefitUpdateDescriptionRequest{ID: id, BenefitDescription: req.BenefitDescription}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitValidDays != 0 {
		if err := h.svc.UpdateUserBenefitValidDays(c.Request.Context(), svcReq.UserBenefitUpdateValidDaysRequest{ID: id, BenefitValidDays: req.BenefitValidDays}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitQuota != 0 {
		if err := h.svc.UpdateUserBenefitQuota(c.Request.Context(), svcReq.UserBenefitUpdateQuotaRequest{ID: id, BenefitQuota: req.BenefitQuota}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.BenefitPrice != 0 {
		if err := h.svc.UpdateUserBenefitPrice(c.Request.Context(), svcReq.UserBenefitUpdatePriceRequest{ID: id, BenefitPrice: req.BenefitPrice}); err != nil {
			status, msg := mapBenefitError(err)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	if req.Enabled != nil {
		var errOp error
		if *req.Enabled {
			errOp = h.svc.EnableUserBenefit(c.Request.Context(), svcReq.UserBenefitIDRequest{ID: id})
		} else {
			errOp = h.svc.DisableUserBenefit(c.Request.Context(), svcReq.UserBenefitIDRequest{ID: id})
		}
		if errOp != nil {
			status, msg := mapBenefitError(errOp)
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"msg": "updated"})
}

// DeleteUserBenefit 删除用户权益
// @Summary      权益管理 - 删除用户权益
// @Description  Soft delete user benefit by ID
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "User Benefit ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /admin/user-benefit/delete/{id} [delete]
func (h *AdminBenefitHandler) DeleteUserBenefit(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteUserBenefit(c.Request.Context(), svcReq.UserBenefitIDRequest{ID: uint(id64)}); err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg": "deleted"})
}

// CheckDeviceModelValidity 检查设备权益有效性
// @Summary      权益管理 - 检查设备权益有效性
// @Description  Check device model benefit validity
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        id   path      int  true "Device Model ID"
// @Success      200  {object}  apiResp.DeviceModelBenefitStatus
// @Failure      400  {object}  map[string]string
// @Router       /admin/benefit/device-model/validity/{id} [get]
func (h *AdminBenefitHandler) CheckDeviceModelValidity(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	req := svcReq.DeviceModelBenefitCheckRequest{
		DeviceModelID: uint(id64),
	}

	res, err := h.svc.CheckDeviceModelBenefitValidity(c.Request.Context(), req)
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	out := apiResp.DeviceModelBenefitStatus{
		DeviceModelID:   res.DeviceModelID,
		Valid:           res.Valid,
		BenefitExpireAt: res.BenefitExpireAt,
		ClientBenefitID: res.ClientBenefitID,
	}
	c.JSON(http.StatusOK, out)
}

// RechargeDeviceModel 为设备充值权益
// @Summary      权益管理 - 为设备充值权益
// @Description  Recharge benefit for device model. operator_id will be automatically filled from JWT token.
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        request body      apiReq.DeviceModelRechargeRequest true "Recharge Request"
// @Success      200     {object}  apiResp.RechargeRecordSummary
// @Failure      400     {object}  map[string]string
// @Failure      401     {object}  map[string]string
// @Router       /admin/benefit/device-model/recharge [post]
func (h *AdminBenefitHandler) RechargeDeviceModel(c *gin.Context) {
	var req apiReq.DeviceModelRechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": parseBenefitJSONError(err)})
		return
	}

	// 从 JWT token 中获取 admin 用户 ID
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user id not found in token"})
		return
	}
	adminUserID := userID.(uint)

	in := svcReq.DeviceModelRechargeRequest{
		DeviceModelID:   req.DeviceModelID,
		ClientBenefitID: req.ClientBenefitID,
		Amount:          req.Amount,
		DurationDays:    req.DurationDays,
		TransactionID:   req.TransactionID,
		OperatorID:      fmt.Sprintf("%d", adminUserID), // 自动填充为纯数字 ID
		Remark:          req.Remark,
	}

	res, err := h.svc.RechargeDeviceModelBenefit(c.Request.Context(), in)
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	out := apiResp.RechargeRecordSummary{
		ID:              res.ID,
		DeviceModelID:   res.DeviceModelID,
		ClientBenefitID: res.ClientBenefitID,
		BenefitName:     res.BenefitName,
		Amount:          res.Amount,
		DurationDays:    res.DurationDays,
		TransactionID:   res.TransactionID,
		OperatorID:      res.OperatorID,
		Remark:          res.Remark,
		CreatedAt:       res.CreatedAt,
	}
	c.JSON(http.StatusOK, out)
}

// ListRechargeRecords 查询设备充值记录
// @Summary      权益管理 - 查询设备充值记录
// @Description  List recharge records for device model with pagination
// @Tags         benefit
// @Accept       json
// @Produce      json
// @Param        device_model_id query     int  true  "Device Model ID"
// @Param        page            query     int  false "Page index (start from 1)"
// @Param        page_size       query     int  false "Page size (1-100)"
// @Success      200             {object}  DTO.PageResult[apiResp.RechargeRecordSummary]
// @Failure      400             {object}  map[string]string
// @Router       /admin/benefit/device-model/recharge-records [get]
func (h *AdminBenefitHandler) ListRechargeRecords(c *gin.Context) {
	deviceModelIDStr := c.Query("device_model_id")
	deviceModelID64, err := strconv.ParseUint(deviceModelIDStr, 10, 64)
	if err != nil || deviceModelID64 == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid device_model_id"})
		return
	}

	var pageReq DTO.PaginationRequest
	if err := c.ShouldBindQuery(&pageReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pagination parameters"})
		return
	}

	list, total, err := h.svc.ListRechargeRecords(c.Request.Context(), uint(deviceModelID64), pageReq.ToModel())
	if err != nil {
		status, msg := mapBenefitError(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	outList := make([]apiResp.RechargeRecordSummary, 0, len(list))
	for _, it := range list {
		outList = append(outList, apiResp.RechargeRecordSummary{
			ID:              it.ID,
			DeviceModelID:   it.DeviceModelID,
			ClientBenefitID: it.ClientBenefitID,
			BenefitName:     it.BenefitName,
			Amount:          it.Amount,
			DurationDays:    it.DurationDays,
			TransactionID:   it.TransactionID,
			OperatorID:      it.OperatorID,
			Remark:          it.Remark,
			CreatedAt:       it.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, DTO.PageResult[apiResp.RechargeRecordSummary]{
		List: outList,
		Meta: DTO.PaginationMeta{
			Page:     pageReq.Page,
			PageSize: pageReq.PageSize,
			Total:    total,
		},
	})
}
