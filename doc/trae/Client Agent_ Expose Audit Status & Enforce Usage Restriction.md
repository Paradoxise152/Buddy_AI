# Client Agent: Expose Audit Status & Enforce Usage Restriction 
 
 This plan updates the client-side API to expose the audit status of agents and restricts assigning agents to devices unless they are approved (AuditStatus == 2). 
 
 ## 1. DTO Updates 
 
 **File:** `internal/api/v1/DTO/response/client_agent_response.go` 
 
 * Add `AuditStatus` field to `ClientAgentDetail` struct. 
 
 ## 2. Service Layer Updates 
 
 **File:** `internal/service/manage/agent_service.go` (`ClientAgentService`) 
 
 * Update `List` method: Ensure the returned `ClientAgentDetail` objects include the `AuditStatus` from `AgentExtra`. 
 
 * Update `Create` method: Ensure the returned response includes the default `AuditStatus` (1). 
 
 **File:** `internal/service/manage/client_device_service.go` (`ClientDeviceService`) 
 
 * Update `SetAgent` method: 
 * After retrieving the agent, check `agent.AgentExtra.AuditStatus`. 
 * If `AuditStatus != 2` (Approved), return a permission denied error (e.g., "agent is not approved"). 
 
 ## 3. Documentation 
 
 * Run `swag init` to reflect the DTO changes in the API documentation.
