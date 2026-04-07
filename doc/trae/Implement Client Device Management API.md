# Client Device Management Implementation Plan

This plan outlines the steps to implement the Client Device Management API, mirroring the Admin functionality but scoped to the authenticated Client's ownership.

## 1. Repository Layer (`internal/repo/device_repo.go`)

Extend `DeviceRepo` to support filtering by both Client (XiaozhiUserID) and DeviceModel.

* **Add Method**: `ListByClient(ctx context.Context, userID int64, modelID *uint, page common.Page) ([]manage.Device, int64, error)`

* **Implementation**:

  * Perform a join query between `ai_device` (for `user_id`) and `asp_device_extras` (for `device_model_id`).

  * Return `[]manage.Device` and total count.

## 2. Service Layer (`internal/service/manage/client_device_service.go`)

Create a new service `ClientDeviceService` to handle business logic with ownership validation.

* **Dependencies**:

  * `DeviceRepo`: For device operations.

  * `ClientRepo`: To resolve `Client ID` (from JWT) to `XiaozhiUserID`.

  * `AgentRepo`: To verify Agent ownership when setting an agent.

  * `DeviceModelRepo` (optional): To validate model existence.

* **Methods**:

  * `List(ctx, clientID uint, modelID *uint, req common.PaginationRequest) (*common.PageResult[DTO.DeviceResponse], error)`

  * `Create(ctx, clientID uint, req CreateDeviceRequest) error`

    * Validate `XiaozhiUserID`.

    * api传入的只是ASP的用户ID。api中不可见小智ID但是你需要用client表关联对应的小智id

  * `Update(ctx, clientID uint, deviceID string, req UpdateDeviceRequest) error`

    * Check device ownership (`Device.UserID == XiaozhiUserID`).

  * `Enable(ctx, clientID uint, deviceID string) error`

    * Check ownership.

  * `Disable(ctx, clientID uint, deviceID string) error`

    * Check ownership.

  * `SetAgent(ctx, clientID uint, deviceID string, agentID string) error`

    * Check device ownership.

    * Check agent ownership (`Agent.UserID == XiaozhiUserID`).

## 3. API Layer (`internal/api/v1/client/device.go`)

Create `ClientDeviceHandler` to handle HTTP requests.

* **Endpoints**:

  * `GET /list`: Query param `model_id`.

  * `POST /create`: Body `CreateDeviceRequest`.

  * `POST /update`: Body `UpdateDeviceRequest`.

  * `POST /enable`: Body `{"id": "..."}`.

  * `POST /disable`: Body `{"id": "..."}`.

  * `POST /set-agent`: Body `{"device_id": "...", "agent_id": "..."}`.

* **DTOs**:

  * Use `common.PaginationRequest`.

  * Create/Update DTOs similar to Admin but potentially simplified (no Owner selection).

## 4. Router (`internal/router/manage/client_router.go`)

Register the new handler under `/manage/client/device`.

* **Middleware**: `JWT`, `RequireRole(RoleClient)`.

## 5. Verification & Documentation

* **Tests**: Run `go test ./...`.

* **Swagger**: Run `swag init` to generate documentation.

* **Deployment**: Run `docker compose up -d --build`.

## Next Steps

Upon confirmation, I will start by modifying the `DeviceRepo` and then proceed layer by layer.
