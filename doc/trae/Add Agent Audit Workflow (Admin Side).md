# Implement Agent Audit Workflow (Admin Side)

This plan implements the agent audit workflow, enabling admins to list agents by audit status and perform approve/reject actions.

## 1. Model Modification
**File:** `internal/model/manage/agent_extra.go`
- Add `AuditStatus` field to `AgentExtra` struct.
  - Type: `int`
  - Default: `1` (Pending)
  - Comment: `1:审核中, 2:通过, 3:拒绝`

## 2. DTO Updates
**File:** `internal/api/v1/DTO/admin/audit.go` (New File)
- Create `ListAgentAuditRequest` struct embedding `common.SearchRequest`.
- Add `AuditStatus` field (`*int`) to allow filtering by specific status.

**File:** `internal/service/DTO/response/agent_manage_response.go`
- Add `AuditStatus` field to `AgentDetail` struct to expose the status in responses.

## 3. Repository Layer
**File:** `internal/repo/agent_repo.go`
- Add `UpdateAuditStatus(ctx context.Context, id string, status int) error` method.
- Add `ListByAuditStatus(ctx context.Context, status *int, keyword string, page common.Page) ([]manage.Agent, int64, error)` method.
- Implementation will use `Joins` to query `asp_agent_extras` combined with `ai_agent` filtering.

## 4. Service Layer
**File:** `internal/service/xiaozhi/agent_manage_service.go`
- Add `ListAgentsByAuditStatus(ctx context.Context, req adminDTO.ListAgentAuditRequest) ([]svcResp.AgentDetail, int64, error)`
- Add `ApproveAgent(ctx context.Context, id string) error` (Sets status to 2)
- Add `RejectAgent(ctx context.Context, id string) error` (Sets status to 3)
- Update `toDetail` helper to map the new `AuditStatus` field.

## 5. Handler & Router
**File:** `internal/api/v1/admin/agent.go`
- Add `ListAudit(c *gin.Context)`: Handles listing with audit status filter.
- Add `Approve(c *gin.Context)`: Handles approval action.
- Add `Reject(c *gin.Context)`: Handles rejection action.

**File:** `internal/router/admin/agent.go`
- Register new routes under `admin/agent`:
  - `GET /audit/list` -> `ListAudit`
  - `POST /audit/:id/approve` -> `Approve`
  - `POST /audit/:id/reject` -> `Reject`

## 6. Documentation
- Add Swagger annotations (`@Summary`, `@Param`, `@Success`) to the new handler methods.
- Run `swag init` to update the API documentation.
