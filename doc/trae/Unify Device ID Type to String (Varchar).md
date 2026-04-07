I will modify the device-related models, repository, and service to consistently use `string` (varchar) for the Device ID, eliminating the inconsistent usage of `int64` and `uint`.

### 1. Update Models
*   **File**: `internal/model/manage/device_extra.go`
    *   Change `DeviceID` from `int64` to `string`.
    *   Update GORM tag to `type:varchar(32);not null;comment:设备ID`.
*   **File**: `internal/model/manage/user_device.go`
    *   Change `DeviceID` from `uint` to `string`.
    *   Update GORM tag to `type:varchar(32);not null;comment:设备ID`.

### 2. Update Repository Logic
*   **File**: `internal/repo/device_repo.go`
    *   **Create**: Remove `strconv.ParseInt`. Assign `ai.ID` (string) directly to `extra.DeviceID`.
    *   **GetByID**: Remove `strconv.ParseInt`. Query `DeviceExtra` using the string ID directly.
    *   **GetByMac / GetBySN**: Remove `strconv.ParseInt`. Use string ID for lookups.
    *   **List**:
        *   Change `devIDs` slice type from `int64` to `string`.
        *   Remove `strconv.ParseInt` in search logic.
        *   Update `uniqueIDs` map to use `string` keys.
        *   Remove `fmt.Sprintf("%d", e.DeviceID)` conversions since `e.DeviceID` will be string.
    *   **ListByUserID / GetByCreator**: Remove `strconv.ParseInt` conversions.
    *   **Update**: Remove `strconv.ParseInt`. Use `device.AiDevice.ID` directly.
    *   **Enable / Disable / Delete**: Remove `strconv.ParseInt` and use string ID in queries.

### 3. Update Service Logic
*   **File**: `internal/service/manage/device_manage_service.go`
    *   **Create**: Update `DeviceExtra` initialization to use `idStr` (string) instead of `id` (int64) for the `DeviceID` field.

### 4. Verification
*   Compile the code to ensure no type mismatches remain.
*   (Implicit) The changes ensure that even if the ID is "xiaozhi_esp32_server.ai_device(id)" (varchar), the system will handle it correctly without trying to parse it as a number.
