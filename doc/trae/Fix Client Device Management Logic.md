# Client Device Management Fix Plan

This plan addresses the security and logic gaps identified in the Client Device Management implementation, specifically ensuring that clients can only operate on devices and device models that belong to their own brands.

## 1. Repo Layer Enhancements

### `DeviceModelRepo` (`internal/repo/device_model_repo.go`)
*   Add `GetByIDAndClient(ctx, modelID, clientID)` method.
    *   This will join `DeviceModel` with `Brand` to verify that `DeviceModel.Brand.ClientID == clientID`.
    *   This ensures that when a client requests to use a `DeviceModel`, it strictly belongs to them.

### `DeviceRepo` (`internal/repo/device_repo.go`)
*   Modify `ListByClient` implementation.
    *   Currently, it filters by `AiDevice.UserID` (XiaozhiUserID).
    *   **New Requirement**: Also join `asp_device_models` and `asp_brands` to verify/filter by `asp_brands.client_id`.
    *   Although `UserID` should implicitly map to `Client`, adding this explicit join chain ensures data integrity and allows for filtering by `DeviceModel` which *must* belong to the client.
    *   Specifically, if `modelID` is provided in the filter, this new join will automatically validate that the model belongs to the client (otherwise the query returns nothing).

## 2. Service Layer Logic Fixes (`internal/service/manage/client_device_service.go`)

### `Create`
*   **Step 1**: Retrieve `XiaozhiUserID` (existing).
*   **Step 2**: **NEW** - Verify `req.DeviceModelID` using `deviceModelRepo.GetByIDAndClient(ctx, req.DeviceModelID, clientID)`.
    *   If not found, return `ErrDeviceModelNotFound` or specific permission error.
    *   This prevents a client from creating a device using another client's model.
*   **Step 3**: Proceed with creation (existing).

### `Update`
*   **Step 1**: Verify Device Ownership (existing `checkDeviceOwnership`).
*   **Step 2**: **NEW** - If `req.DeviceModelID` is present:
    *   Verify ownership using `deviceModelRepo.GetByIDAndClient`.
    *   This prevents a client from switching a device to another client's model.
*   **Step 3**: Proceed with update.

### `List`
*   The `List` method calls `repo.ListByClient`. With the repo update above, this will now strictly enforce the `Client -> Brand -> DeviceModel -> Device` chain.

## 3. Implementation Steps

1.  **Modify `DeviceModelRepo`**: Add `GetByIDAndClient` interface and implementation.
2.  **Modify `DeviceRepo`**: Update `ListByClient` to include joins with `asp_device_models` and `asp_brands`.
3.  **Modify `ClientDeviceService`**:
    *   Inject `DeviceModelRepo` into the service.
    *   Update `Create` and `Update` methods to validate model ownership.

## 4. Verification
*   Run `go test ./...` to ensure no regressions.
*   (Self-Check) Ensure the logic flow: `Client -> Brand -> DeviceModel` is strictly respected in all operations.
