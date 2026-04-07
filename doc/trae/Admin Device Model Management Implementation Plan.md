I will implement the Client Voice API (List, Detail, Search) following the project's architecture (DTO -> API -> Service -> Repo).

### 1. Repo Layer

* **Modify** `internal/repo/ai_tts_voice_repo.go`:

  * Add `Search` method interface and implementation to support keyword search (by Name or Remark).

  * Ensure `List` and `GetByID` are ready for service usage.

### 2. DTO Layer

* **Create** `internal/api/v1/DTO/request/client_voice_request.go`:

  * Define `ClientVoiceListRequest` (embedding `PaginationRequest`).

  * Define `ClientVoiceSearchRequest` (embedding `SearchRequest`).

* **Reuse** `internal/api/v1/DTO/response/voice_response.go` (`VoiceResponse`) as the output structure.

### 3. Service Layer

* **Modify** `internal/service/manage/errors.go`:

  * Add `ErrVoiceNotFound` for semantic error handling.

* **Create** `internal/service/manage/client_voice_service.go`:

  * Define `ClientVoiceService` interface.

  * Implement `List`, `Detail`, and `Search` methods using `AiTtsVoiceRepo`.

  * Ensure semantic errors are returned.

### 4. API Layer

* **Create** `internal/api/v1/manage/voice.go`:

  * Implement `ClientVoiceHandler` with `List`, `Detail`, and `Search` methods.

  * Add Swagger annotations for documentation.

  * Use `PageResult[T]` for list responses.

### 5. Router Layer

* **Create** `internal/router/manage/voice.go`:

  * Implement `InitClientVoiceRouter` to register routes under `/manage/voice` group.

  * Apply `JWTAuth` and `RequireRole(RoleClient)` middleware.

* **Modify** `internal/initialize/router.go`:

  * Call `InitClientVoiceRouter` to activate the new routes.

### 6. Verification

* **Run** `doc/.my/run.sh` to generate Swagger docs and verify the implementation.

