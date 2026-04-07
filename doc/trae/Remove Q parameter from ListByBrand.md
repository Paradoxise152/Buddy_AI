我将执行以下计划来移除 `q` 参数：

### 1. 修改 Request DTO

**文件**: [client\_device\_model\_request.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/api/v1/DTO/request/client_device_model_request.go)

* <br />

* 直接让它等同于 `common.PaginationRequest`，

### 2. 修改 Service 层

**文件**: [client\_device\_model\_service.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/service/manage/client_device_model_service.go)

* 更新 `ListByBrand` 方法。

* 调用 `repo.Search` 时，修改以适应新的DTO，去除不必要字段

### 3. 修改 Handler 层

**文件**: [device\_model.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/api/v1/manage/device_model.go)

* 更新 Swagger 注释，移除 `@Param q query string`。

* 代码逻辑本身不需要大改，因为 `ShouldBindQuery` 会自动适应 Struct 的变化。

### 4. 检查 Repo 层 (如有必要)

* 检查 `repo.Search` 是否在 `q` 为空时表现正常（通常是的，会忽略该条件）。

我将首先修改 DTO，然后是 Service 和 Handler。
