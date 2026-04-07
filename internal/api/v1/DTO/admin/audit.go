package admin

import "ASP/internal/api/v1/DTO/common"

type ListAgentAuditRequest struct {
	DTO.SearchRequest
	AuditStatus *int `json:"audit_status" form:"audit_status"`
}
