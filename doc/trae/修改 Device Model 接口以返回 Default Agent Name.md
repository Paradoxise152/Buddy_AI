我将分两步修改代码，以在 `/manage/client/device-model/brand/{brand_id}` 接口响应中包含 `default_agent` 的名字。

### 1. 修改响应 DTO
在 `internal/api/v1/DTO/response/device_model_response.go` 文件中，向 `DeviceModelResponse` 结构体添加 `DefaultAgentName` 字段。

```go
type DeviceModelResponse struct {
    // ... 现有字段
    DefaultAgentID   string    `json:"default_agent_id"`
    DefaultAgentName string    `json:"default_agent_name"` // 新增字段
    // ...
}
```

### 2. 修改 Service 层转换逻辑
在 `internal/service/manage/client_device_model_service.go` 文件中，更新 `toResponse` 方法，将查询到的 Agent 名字赋值给新字段。

```go
func (s *clientDeviceModelService) toResponse(model *manage.DeviceModel) *response.DeviceModelResponse {
    return &response.DeviceModelResponse{
        // ... 现有字段映射
        DefaultAgentID:   model.DefaultAgentID,
        DefaultAgentName: model.DefaultAgent.AgentName, // 新增映射
        // ...
    }
}
```

Repo 层 (`internal/repo/device_model_repo.go`) 的 `Search` 方法已经包含了 `.Preload("DefaultAgent")`，因此不需要修改数据库查询逻辑。
