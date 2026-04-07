I will implement the client profile and password update interfaces following the project's existing architecture (Handler -> Service -> Repo).

### 1. DTO Definition
Create `internal/api/v1/DTO/request/client_profile_request.go`:
- `ClientUpdateProfileRequest`: Fields `Username` (string), `Email` (string).
- `ClientUpdatePasswordRequest`: Fields `OldPassword` (string), `NewPassword` (string).

### 2. Service Layer
Create `internal/service/manage/client_profile_service.go`:
- Interface `ClientProfileService`.
- Implementation `clientProfileService`.
- **Methods**:
  - `UpdateProfile(ctx, clientID, req)`: Calls `repo.UpdateName` and `repo.UpdateEmail`.
  - `UpdatePassword(ctx, clientID, oldPassword, newPassword)`: 
    - Retrieves client via `repo.GetByID`.
    - Verifies `oldPassword` using `client.CheckPassword`.
    - Updates password via `repo.UpdatePassword`.

### 3. API Layer
Create `internal/api/v1/manage/profile.go`:
- `ClientProfileHandler` struct.
- **Endpoints**:
  - `UpdateProfile`: PUT `/profile`. Updates username and email.
  - `UpdatePassword`: PUT `/password`. Updates password and invalidates current JWT token (Logout).

### 4. Router Configuration
Create `internal/router/manage/profile.go`:
- Register routes under `/api/v1/manage/client`.
- Add `InitClientProfileRouter` to `internal/initialize/router.go`.

### 5. Swagger Documentation
- Add Swagger annotations to the new handler methods.
- Ensure `swag init` is run (or instructions provided, though I will try to generate it if possible or just leave the annotations as requested).

### 6. Testing
Create `tests/client_profile_test.go`:
- Implement integration tests for the new endpoints.
- Ensure >70% code coverage for the new modules.
- Use `httptest` with a mock or test database environment.
