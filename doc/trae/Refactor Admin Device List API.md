I will refactor the `/admin/device/list` implementation to simplify the query logic as requested.

### 1. Request DTO Refactoring

**File:** [device\_request.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/api/v1/DTO/request/device_request.go)

* Modify `DeviceSearchRequest` to `DeviceListRequest`.

* Remove `IsActivated`, `Enabled`, and embedded `common.SearchRequest`.

* `use internal/api/v1/DTO/common/pagination.go` (for page, pagesize, sort, desc).

* Retain `DeviceModelID *uint` as the only specific filter.

### 2. Repository Layer Refactoring

**File:** [device\_repo.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/repo/device_repo.go)

* **Interface Update:**

  * Change `List(ctx, page, keyword)` to `List(ctx, page, deviceModelID *uint)`.

  * Remove `ListByDeviceModelID` (as it will be covered by the new `List`).

* **Implementation Update:**

  * Rewrite `List` to filter by `device_model_id` (if provided) and apply pagination, removing the old keyword search logic.

  * Remove the `ListByDeviceModelID` method.

### 3. Service Layer Refactoring

**File:** [device\_manage\_service.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/service/manage/device_manage_service.go)

* Update `List` method to use the new `DeviceListRequest` and call `repo.List` with `req.DeviceModelID`.

**File:** [client\_device\_model\_service.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/service/manage/client_device_model_service.go)

* Update `Delete` method (which used `ListByDeviceModelID` for validation) to use the new `repo.List` method.

### 4. Handler Layer Refactoring

**File:** [admin/device.go](file:///Users/liuzhouyang/Desktop/Projects/ASP/internal/api/v1/admin/device.go)

* Update `List` handler to bind the new `DeviceListRequest` structure.

