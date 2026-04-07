I will implement the `DeviceModel` management for Client users, following the existing architecture and ensuring strict data isolation (Client can only manage their own brands' models).

### 1. DTO Definition

Create request DTOs for client-side operations in `internal/api/v1/DTO/request/client_device_model_request.go`:

* `ClientDeviceModelCreateRequest`: For creating a new model (includes `BrandID`, `Name`, `Board`, etc.).

* `ClientDeviceModelUpdateRequest`: For updating an existing model.

* `ClientDeviceModelSearchRequest`: For searching/listing models (embeds `PaginationRequest` and `Q`).

### 2. Service Layer Implementation

Create `internal/service/manage/client_device_model_service.go` implementing `ClientDeviceModelService` interface:

* **Dependencies**: Inject `DeviceModelRepo`, `BrandRepo`, and `DeviceRepo`.

* **Authorization**: All methods will accept `clientID` and verify that the target `Brand` or `DeviceModel` belongs to that client.

* **Integrity Check**:

  * In `Delete`, query `DeviceRepo` to ensure no devices (`asp_device_extras`/`ai_device`) are currently using this model before deletion.

* **Transaction**: Use transactions for creation/updates if multiple tables are involved (though primarily `asp_device_models` is touched, we will ensure consistency).

* **Methods**: `Create`, `Update`, `Delete`, `ListByBrand`, `Search`.

### 3. Handler Layer Implementation

Create `internal/api/v1/manage/device_model.go`:

* **Context Extraction**: Retrieve `clientID` from the authentication middleware context.

* **Error Handling**: Map service errors (e.g., "Brand not owned by client", "Model in use") to semantic HTTP errors.

* **Response**: Use `PageResult` for list/search endpoints.

### 4. Router Configuration

Create `internal/router/manage/device_model.go` and register it in `internal/initialize/router.go`:

* Group: `v1/manage/device-models` (or similar).

* Middleware: Apply authentication and role check (Client role).

* Routes:

  * `POST /create` (Create)

  * `PUT /update/:id` (Update)

  * `DELETE /delete/:id` (Delete)

  * `GET /search`(Search)

  * `GET /list`(List)

  * `GET /brand/:brand_id` (List by Brand)

### 5. Documentation

* Run `swag init` to update Swagger documentation.

