I will implement the Agent Management for Client users as follows:

1. **Define DTOs** (`internal/api/v1/DTO/manage/agent.go`):

   * Create `CreateAgentRequest` (Name, Prompt, VoiceID, etc.).

   * Create `UpdateAgentRequest` (ID, Name, Prompt, VoiceID, etc.).

   * Create `AgentResponse` to map `AiAgent` fields.

   * Reuse `DTO.SearchRequest` and `DTO.PageResult` for listing/searching.

2. **Create Repository** (`internal/repo/agent_repo.go`):\
   确保该repo实现正确的情况下：

   * Implement `AgentRepo` interface.

   * **Sync Logic**: Operations will involve both `xiaozhi.AiAgent` (Xiaozhi DB) and `manage.AgentExtra` (ASP DB).

   * **Transaction**: Use GORM transactions to ensure atomicity between both tables.

   * **Search**: Implement search by name using `xiaozhi.AiAgent`.

3. **Create Service** (`internal/service/manage/agent_service.go`):

   * Implement business logic.

   * **Coupling**: Retrieve the `Client` entity to get `XiaozhiUserID`, then use this ID to associate the Agent.

   * **Validation**: Ensure Clients can only operate on their own agents.

4. **Create Handler** (`internal/api/v1/manage/agent.go`):

   * Implement endpoints: `List` (with search), `Create`, `Update`, `Delete`.

   * Return semantic error messages.

   * Use `PageResult` for pagination.

5. **Register Routes** (`internal/router/manage/agent.go`):

   * Register routes under `/manage/agent`.

   * Apply `middleware.RequireRole(middleware.RoleClient)` for authorization.

6. **Swagger Documentation**:

   * Add Swagger annotations to the handler methods.

   * Update Swagger documentation.

   * 运行测试和构建脚本

