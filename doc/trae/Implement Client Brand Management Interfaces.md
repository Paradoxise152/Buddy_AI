# Implement Client Brand Management Interfaces

I will implement a set of interfaces for clients to manage their brands (Create, Delete, List, Query). These interfaces will be scoped to the authenticated client.

## 1. Repository Layer (`internal/repo/brand_repo.go`)

* Add `CountDeviceModelsByBrandID(ctx, brandID)` to count device types (models) for a brand.

* Add `CountDevicesByBrandID(ctx, brandID)` to count device instances for a brand.

* Implement these methods in `brandRepo`.

## 2. DTOs (`internal/api/v1/DTO/client/brand.go`)

* Create new DTOs specifically for the client-side brand management to separate from admin DTOs and include required statistics.

* `BrandCreateRequest`: Name, Description.

* `BrandResponse`: ID, Name, Description, DeviceTypeCount, DeviceCount, CreatedAt.

* `BrandListResponse`: List of `BrandResponse` and Pagination Meta.

## 3. Service Layer (`internal/service/manage/client_manage_service.go`)

* Add `ListClientBrandsWithCounts` method:

  * Calls `repo.ListByClientID`.

  * Iterates results to fetch `DeviceTypeCount` and `DeviceCount` for each brand.

  * Returns `[]BrandResponse` (mapped from DTO).

* Add `SearchClientBrandsWithCounts` method:

  * Similar to list but filters by name keyword.

* Add `DeleteClientBrand` method:

  * Accepts `brandID` and `clientID`.

  * Verifies the brand belongs to the client before deletion.

  * Performs soft delete.

* `CreateBrand` already exists and accepts `ClientID`, so we can reuse it but ensure the handler passes the context's `ClientID`.

## 4. API Layer (Handler) (`internal/api/v1/manage/brand.go`)

* Create a new `ClientBrandHandler`.

* Implement `Create`:

  * Bind JSON.

  * Get `userID` (ClientID) from context.

  * Call `service.CreateBrand`.

* Implement `Delete`:

  * Get `id` from URI.

  * Get `userID` (ClientID) from context.

  * Call `service.DeleteClientBrand`.

* Implement `List`:

  * Bind Pagination Query.

  * Get `userID` (ClientID) from context.

  * Call `service.ListClientBrandsWithCounts`.

* Implement `Query` (Search):

  * Bind `keyword` and Pagination.

  * Get `userID` (ClientID) from context.

  * Call `service.SearchClientBrandsWithCounts`.

* Add Swagger annotations for all endpoints.

## 5. Router (`internal/router/manage/brand.go`)

* Register the new handlers under a group (e.g., `/manage/brand`).

* Apply authentication middleware (implicit in the existing router structure for `manage` group).

* 要求client身份

## 6. Verification

* I will verify the implementation by compiling the code.

* 确保测试通过

