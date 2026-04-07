# Plan: Device Model Sample Images (multi)

## Goal
Add support for multiple sample images on device models (`image_urls`), with upload support in common upload, and full CRUD exposure under both `/admin/device-model/*` and `/manage/client/device-model/*`. Update all related DTOs and Swagger.

## Multi-image storage approach
Use a JSON array column in MySQL to store multiple URLs.
- Model field: `ImageURLs StringList` (custom type) mapped to `type:json` (or `longtext` fallback if needed).
- API request/response field: `image_urls: []string`.
- For updates, use `*[]string` in request DTOs to distinguish **omit** vs **set empty list** (allow clearing).

## Steps
1. **Common upload**
   - Add new biz_type `device_model_image` (or `device_model_sample`) to `internal/model/common/upload.go`.
   - Extend validation + key generation in `internal/service/common/upload_service.go` (image only, size limit).
   - Add `device_model_image_limit_mb` to `UploadConfig` + `config.yaml` + `config.example.yaml`.
   - Update Swagger comment in `internal/api/v1/common/upload.go`.

2. **Model + storage**
   - Add `ImageURLs` field to `internal/model/manage/device_model.go`.
   - Implement a small custom type (e.g., `StringList`) with `Scan/Value` to marshal/unmarshal JSON arrays.

3. **DTOs**
   - Update admin device model requests/responses: `internal/api/v1/DTO/request/device_model_request.go`, `internal/api/v1/DTO/response/device_model_response.go`.
   - Update client device model requests: `internal/api/v1/DTO/request/client_device_model_request.go`.

4. **Services**
   - Admin `DeviceModelService`: populate `ImageURLs` on all create, update, and responses.
   - Client `ClientDeviceModelService`: same for create/update/get/list/search.

5. **Handlers + Swagger**
   - Ensure `image_urls` is included in request/response payloads for:
     - `/admin/device-model/*`
     - `/manage/client/device-model/*`
   - Swagger updates are automatic via DTOs; add notes if needed.

## Out of Scope
- Database migration script for the new JSON column.

