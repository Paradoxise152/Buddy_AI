I have analyzed the requirements and the existing codebase. Here is the implementation plan to create the Admin Device Management interface.

# Implementation Plan

## 1. Database & Models

* **Modify** **`DeviceExtra`** **Model**:

  * Add `IsActivated` field (boolean, default false) to `internal/model/manage/device_extra.go`.

  * Ensure the struct tags support GORM auto-migration.

* **Data Synchronization**:

  * Ensure `AiDevice` (Xiaozhi core) and `DeviceExtra` (ASP extension) are always updated in a transaction.

  * Address the ID type mismatch (`string` vs `int64`) by generating numeric IDs (e.g., Snowflake or Nanosecond timestamp) for `AiDevice` that can be parsed into `DeviceExtra.DeviceID`.

# 2. Repository Layer (`internal/repo/device_repo.go`)

Refactor and extend the existing `DeviceRepo`:

* **Create**: Update to accept `IsActivated` and set it in `DeviceExtra`. Use a transaction to create both `AiDevice` and `DeviceExtra`.

* **GetByMac**: Implement search by MAC address.

* **GetBySn**: Ensure it fetches both parts of the device data.

* **List**: Update to support `SearchRequest` (filtering by Keywords matching MAC, Name, or SN).

* **Update**: Ensure updates to fields like `IsActivated` are propagated.

* **Soft Delete Handling**: Check existence before Create/Update/Delete.

## 3. DTO Definitions

Create new DTOs in `internal/api/v1/DTO/`:

* **Requests (`DTO/request/device_request.go`)**:

  * `CreateDeviceRequest`: Fields for Model (Board), Name (Alias), MAC, IsActivated (optional).

  * `UpdateDeviceRequest`: Fields for updating device details.

  * `DeviceStatusRequest`: For Enable/Disable/Activate actions.

* **Responses (`DTO/response/device_response.go`)**:

  * `DeviceResponse`: A composite view of `AiDevice` and `DeviceExtra` fields.

## 4. Service Layer (`internal/service/manage/device_service.go`)

Create `DeviceManageService` to encapsulate business logic:

* **ID Generation**: Generate unique numeric IDs for new devices.

* **Transaction Management**: Coordinate updates to both tables.

* **Validation**: Check for duplicate MACs or SNs before creation.

* **Error Handling**: Return defined error types (e.g., `ErrDeviceNotFound`, `ErrDeviceAlreadyExists`).

## 5. API Handler (`internal/api/v1/admin/device.go`)

Implement Gin handlers following the `/admin/client` style:

* **Endpoints**:

  * `POST /device/create`: Create device.

  * `PUT /device/update/:id`: Update device.

  * `PUT /device/disable`: Enable/Disable.

  * `PUT /device/enable`: Enable/Disable.

  * `PUT /device/activate/:id`: Activate.

  * `GET /device/list`: List with pagination and search.

  * `GET /device/mac/:mac`: Search by MAC.

  * `GET /device/sn/:sn`: Search by SN.

* **Response Format**: Use `PageResult` for lists and standard JSON responses for others.

## 6. Routing & Documentation

* **Router**: Register new routes in `internal/router/admin/device.go` under the `admin` group. uses JWT and admin Role 

* **Swagger**: Add annotations to all handlers to generate API documentation.

