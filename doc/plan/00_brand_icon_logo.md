# Plan: Brand Icon & Logo Upload

## Goal
Add a common logo upload capability (admin + client), add `icon_url` to brand model, and wire create/update/list/detail endpoints under `/admin/brand/*` and `/manage/client/brand/*` to accept, persist, and return `icon_url`. Update all related DTOs and Swagger docs.

## Steps
1. **Upload (common)**
   - Add a new `biz_type` for brand logo (e.g., `brand_logo`) in `internal/model/common/upload.go`.
   - Extend `internal/service/common/upload_service.go` validation and key generation for logo uploads (image types + size limit).
   - Update `internal/api/v1/common/upload.go` Swagger comment to include the new logo biz_type (and clarify admin/client usage).

2. **Brand model & repo**
   - Add `IconURL` (`icon_url`) to `internal/model/manage/brand.go`.
   - Extend `internal/repo/brand_repo.go` with an update method for icon_url.

3. **DTOs (API + service layer)**
   - Update admin brand DTOs: `internal/api/v1/DTO/request/brand_request.go`, `internal/api/v1/DTO/response/brand_response.go`.
   - Update client brand DTOs: `internal/api/v1/DTO/request/client_brand_request.go`, `internal/api/v1/DTO/response/client_brand_response.go`.
   - Update service DTOs: `internal/service/DTO/request/client_manage_request.go`, `internal/service/DTO/response/client_manage_response.go`.

4. **Services**
   - Admin brand (manage service): include icon_url in create, detail, list/search responses; add/update icon_url in update flow.
   - Client brand service: include icon_url in create/update and all responses (list/search/get).

5. **Handlers + Swagger**
   - `/admin/brand/*`: accept icon_url in create/update, return icon_url in detail/list/search.
   - `/manage/client/brand/*`: accept icon_url in create/update, return icon_url in list/search/get.
   - Update Swagger annotations accordingly.

## Out of Scope
- Database migration scripts (unless requested).

