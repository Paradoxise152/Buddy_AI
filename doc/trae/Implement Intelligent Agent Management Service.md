I will implement the Intelligent Agent Management Service in the Admin module as follows:

### 1. Repository Layer (`internal/repo/agent_repo.go`)
- **Action**: Add a `Search` method to the `AgentRepo` interface and its implementation.
- **Details**:
  - `Search(ctx context.Context, name string, page common.Page) ([]manage.Agent, int64, error)`
  - Implementation will filter by `agent_name` using `LIKE` query.

### 2. DTO Layer
- **Request DTOs** (`internal/api/v1/DTO/request/agent_request.go`):
  - `AgentCreateRequest`: Fields for creating an agent (e.g., `AgentName`, `AgentCode`, `Description`, etc.).
  - `AgentUpdateRequest`: Fields for updating an agent.
- **Response DTOs** (`internal/api/v1/DTO/response/agent_response.go`):
  - `AgentDetail`: Full agent details including extra info.
  - `AgentSummary`: Summary for list views.

### 3. Service Layer (`internal/service/manage/agent_manage_service.go`)
- **Action**: Create `AgentManageService` interface and implementation.
- **Dependencies**: `repo.AgentRepo`.
- **Methods**:
  - `CreateAgent`
  - `GetAgentByID`
  - `SearchAgentsByName` (Handles both List and Search)
  - `UpdateAgent`
  - `DeleteAgent`

### 4. API Layer (`internal/api/v1/admin/agent.go`)
- **Action**: Create `AdminAgentHandler`.
- **Endpoints**:
  - `POST /admin/agent/create`: Create Agent.
  - `GET /admin/agent/detail/:id`: Get Agent Detail.
  - `GET /admin/agent/list`: List Agents (Pagination).
  - `GET /admin/agent/search`: Search Agents by Name.
  - `PUT /admin/agent/update/:id`: Update Agent.
  - `DELETE /admin/agent/delete/:id`: Delete Agent.

### 5. Router Layer (`internal/router/admin/agent.go`)
- **Action**: Create a new router setup function for agent routes.
- **Registration**: Register the routes under the `/admin/agent` group with JWT authentication.
