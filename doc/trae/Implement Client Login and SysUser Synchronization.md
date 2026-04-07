I will implement the client login logic and synchronization with `SysUser` as requested.

### 1. Update Repo Layer (`internal/repo/client_repo.go`)
-   Update `ClientRepo` struct and `NewClientRepo` to accept `xiaozhiDB` (to manage `sys_user`).
-   Update `Create` method:
    -   Create `xiaozhi.SysUser` first to obtain an ID.
    -   Create `manage.Client` linking `XiaozhiUserID` to the `SysUser` ID.
    -   Ensure transactional consistency (Best Effort for cross-DB).
-   Update `SoftDelete` method:
    -   Soft delete `manage.Client`.
    -   Disable `xiaozhi.SysUser` (set status to 0, password to "Deleted").
-   Update `UpdatePassword`, `UpdateName`, `Enable`, `Disable` methods to sync changes to `SysUser`.

### 2. Update Dependents
-   Update `NewClientRepo` calls in:
    -   `internal/router/admin/client.go`
    -   `internal/router/admin/brand.go`
    -   `tests/repo/client_repo_test.go` (if applicable)

### 3. Create DTOs
-   Create `internal/api/v1/DTO/request/client_login_request.go`:
    -   `ClientLoginRequest` (Username, Password).
-   Create `internal/api/v1/DTO/response/client_login_response.go`:
    -   `ClientLoginResponse` (Token, ClientInfo).

### 4. Create Service Layer (`internal/service/manage/auth_service.go`)
-   Define `ClientAuthService` interface.
-   Implement `Login`:
    -   Authenticate using `ClientRepo`.
    -   Generate JWT token with role "client".
-   Implement `Logout` (token invalidation logic similar to Admin).

### 5. Create API Layer (`internal/api/v1/manage/auth.go`)
-   Create directory `internal/api/v1/manage`.
-   Implement `ClientAuthHandler`:
    -   `Login`: Handle login request.
    -   `Logout`: Handle logout request.

### 6. Create Router Layer (`internal/router/manage/auth.go`)
-   Create directory `internal/router/manage`.
-   Implement `InitClientAuthRouter`:
    -   Register `/manage/auth/login` and `/manage/auth/logout`.
    -   Apply `JWTAuth` and `RequireRole(RoleClient)` for protected routes (logout).

### 7. Register Router
-   Update `internal/initialize/router.go` to initialize the new `manage` router.
