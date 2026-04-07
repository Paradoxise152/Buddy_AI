The analysis shows that the `Update` method in `internal/repo/device_model_repo.go` uses `gorm.DB.Save(m)` to update the device model. However, the `m` object is retrieved via `GetByID`, which preloads `Brand` and `DefaultAgent` associations. When `Save(m)` is called, GORM attempts to save these associated structs as well, which causes issues (likely due to validation, permission checks, or cross-table/db complications), preventing the update or causing it to fail silently/loudly.

To fix this, I will modify `internal/repo/device_model_repo.go` to explicitly omit the `Brand` and `DefaultAgent` associations during the update operation. This ensures only the `asp_device_models` table columns are updated, including the foreign keys (`BrandID`, `DefaultAgentID`), without touching the associated entities.

**Plan:**

1. Modify `internal/repo/device_model_repo.go`:

   * Update the `Update` method to add `.Omit("Brand", "DefaultAgent")` before calling `.Save(m)`.

