# Admin Device Management Refactoring Plan

## 1. Rename `device_type` to `device_model`
Replace all occurrences of `device_type` with `device_model` in the Admin Device Management module to ensure consistency.

### 1.1 Model & DTO Changes
- **`internal/model/manage/device_extra.go`**:
    - Rename `DeviceTypeID` -> `DeviceModelID` (JSON: `device_model_id`)
    - Rename `DeviceType` -> `DeviceModel` (JSON: `device_model`)
- **`internal/api/v1/DTO/request/device_request.go`**:
    - Rename `DeviceTypeID` -> `DeviceModelID` in `CreateDeviceRequest` and `UpdateDeviceRequest`.
- **`internal/api/v1/DTO/response/device_response.go`**:
    - Rename `DeviceTypeID` -> `DeviceModelID`.

### 1.2 Repository Changes
- **`internal/repo/device_repo.go`**:
    - Rename `ListByDeviceTypeID` method to `ListByDeviceModelID`.
    - Update raw SQL/Updates map keys from `device_type_id` to `device_model_id` (if any manual maps exist).

### 1.3 Service Changes
- **`internal/service/manage/device_manage_service.go`**:
    - Update business logic to use `DeviceModelID`.
    - Update `toResponse` mapping.

---

## 2. Enhance Device Creation
Return the generated Device ID upon successful creation.

- **`internal/service/manage/device_manage_service.go`**:
    - Update `Create` method signature to return `(string, error)`.
- **`internal/api/v1/admin/device.go`**:
    - Update `Create` handler to return JSON `{"id": "...", "msg": "created"}`.

---

## 3. Extend Activate/Enable/Disable Interfaces
Add support for operating devices by MAC Address and Serial Number (SN), reusing the existing logic.

### 3.1 Service Layer (`internal/service/manage/device_manage_service.go`)
- Add the following methods:
    - `EnableByMac(ctx, mac)`, `EnableBySn(ctx, sn)`
    - `DisableByMac(ctx, mac)`, `DisableBySn(ctx, sn)`
    - `ActivateByMac(ctx, mac)`, `ActivateBySn(ctx, sn)`
- *Implementation Strategy*: Retrieve the device using `GetByMac`/`GetBySN` and reuse the core update logic.

### 3.2 API Layer (`internal/api/v1/admin/device.go`)
- Add corresponding handlers:
    - `EnableByMac`, `EnableBySn`
    - `DisableByMac`, `DisableBySn`
    - `ActivateByMac`, `ActivateBySn`

### 3.3 Router (`internal/router/admin/device.go`)
- Register new endpoints:
    - `PUT /admin/device/enable/mac/:mac`
    - `PUT /admin/device/enable/sn/:sn`
    - `PUT /admin/device/disable/mac/:mac`
    - `PUT /admin/device/disable/sn/:sn`
    - `PUT /admin/device/activate/mac/:mac`
    - `PUT /admin/device/activate/sn/:sn`
