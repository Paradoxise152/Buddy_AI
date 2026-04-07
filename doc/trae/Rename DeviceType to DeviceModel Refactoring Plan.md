I have analyzed the codebase and identified the locations where `DeviceTypeID` and `DeviceType` are used. The goal is to rename them to `DeviceModelID` and `DeviceModel` respectively, including database column renaming, to better align with the `asp_device_models` table name.

# Implementation Plan

## 1. Database Schema Migration (SQL)

* **Objective**: Rename the column `device_type_id` to `device_model_id` in the `asp_device_extras` table and update the foreign key constraint.
* **Action**: Create a SQL migration script `doc/sql/rename_device_type_to_model.sql`.
* **Steps**:
    1.  Drop the existing foreign key constraint `fk_asp_device_extras_device_type`.
    2.  Change the column `device_type_id` to `device_model_id` (using `ALTER TABLE ... CHANGE`).
    3.  Add the new foreign key constraint `fk_asp_device_extras_device_model` referencing `asp_device_models(id)`.

## 2. Codebase Refactoring (Go)

* **Objective**: Rename struct fields, function parameters, and JSON tags in Go files.
* **Files to Modify**:
    *   **Models**:
        *   `internal/model/manage/device_extra.go`: Rename `DeviceTypeID` -> `DeviceModelID`, `DeviceType` -> `DeviceModel`. Update JSON/GORM tags.
    *   **DTOs**:
        *   `internal/api/v1/DTO/request/device_request.go`: Rename `DeviceTypeID` -> `DeviceModelID` and JSON tags.
        *   `internal/api/v1/DTO/response/device_response.go`: Rename `DeviceTypeID` -> `DeviceModelID` and JSON tags.
        *   `internal/api/v1/DTO/response/client_brand_response.go`: Rename `DeviceTypeCount` -> `DeviceModelCount`.
        *   `internal/api/v1/DTO/response/client_profile_response.go`: Rename `DeviceTypeCount` -> `DeviceModelCount`.
    *   **Repositories**:
        *   `internal/repo/device_repo.go`: Rename method `ListByDeviceTypeID` -> `ListByDeviceModelID` and update implementation logic.
    *   **Services**:
        *   `internal/service/manage/device_manage_service.go`: Update references in `Create` and `Update` methods.
        *   `internal/service/manage/client_brand_service.go`: Update usage of `DeviceTypeCount`.
        *   `internal/service/manage/client_profile_service.go`: Update usage of `DeviceTypeCount`.
    *   **Tests**:
        *   `tests/service/manage/client_profile_test.go`: Update assertions.

## 3. Execution Order

1.  **Create SQL Script**: Generate the migration script first so the user can verify the database changes.
2.  **Refactor Code**: Apply changes to Go files systematically.
3.  **Verification**: Ensure compilation succeeds.

This plan ensures a safe migration by handling the database schema change explicitly and then updating the application code to match.
