I have analyzed the requirements and the existing codebase. Here is the implementation plan to add CRUD operations for `AiAgentTemplate` for Admin and List/Detail for Client.

## 1. Model Modification
- **File**: `internal/model/xiaozhi/agent.go`
- **Action**: Add `DeletedAt gorm.DeletedAt` field to `AiAgentTemplate` struct to support the requested soft delete functionality.

## 2. Repository Layer
- **New File**: `internal/repo/xiaozhi/agent_template_repo.go`
- **Functionality**:
    - `Create(template *model.AiAgentTemplate) error`
    - `Update(template *model.AiAgentTemplate) error`
    - `Delete(id string) error` (Soft delete)
    - `GetByID(id string) (*model.AiAgentTemplate, error)`
    - `Search(req DTO.SearchRequest) ([]model.AiAgentTemplate, int64, error)`
- **Logic**: Ensure `First()` or existence check is performed before Update/Delete operations.

## 3. DTO Layer
- **New File**: `internal/api/v1/DTO/admin/agent_template.go`
    - `AgentTemplateCreateReq`: Fields for creating a template.
    - `AgentTemplateUpdateReq`: Fields for updating.
    - `AgentTemplateResp`: Full response structure.
- **New File**: `internal/api/v1/DTO/manage/agent_template.go`
    - `AgentTemplateSimpleResp`: Simplified response for clients (if needed, or reuse Admin DTO if fields are same).

## 4. Service Layer
- **New File**: `internal/service/admin/agent_template_service.go`
    - Implement `Create`, `Update`, `Delete`, `Get`, `List` logic.
    - Return defined custom errors (e.g., `ErrNotFound`, `ErrInvalidParams`).
- **New File**: `internal/service/manage/agent_template_service.go`
    - Implement `Get` and `List` logic for clients.

## 5. Handler Layer
- **New File**: `internal/api/v1/admin/agent_template.go`
    - `Create`, `Update`, `Delete`, `Detail`, `List` handlers.
    - Use `DTO.SearchRequest` and `DTO.PageResult`.
    - Add Swagger annotations.
- **New File**: `internal/api/v1/manage/agent_template.go`
    - `Detail`, `List` handlers.
    - Add Swagger annotations.

## 6. Router Layer
- **New File**: `internal/router/admin/agent_template.go`
    - Register routes: `POST /create`, `PUT /update/:id`, `DELETE /delete/:id`, `GET /detail/:id`, `GET /list`.
- **New File**: `internal/router/manage/agent_template.go`
    - Register routes: `GET /detail/:id`, `GET /list`.

## 7. Verification
- Verify the soft delete behavior.
- Verify pagination and search using `DTO.SearchRequest`.
- Run `swag init` to update documentation.
