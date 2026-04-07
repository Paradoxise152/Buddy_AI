# Client Model 与 Xiaozhi 用户关联关系报告

本文档基于 `ASP` 项目 `internal/model` 和 `internal/repo` 层的实现，详细说明了 `Client` 模型与 `Xiaozhi` 用户体系的关联机制。

## 1. 核心结论

**ASP 系统中的 `Client` (客户) 与 Xiaozhi 系统中的 `SysUser` (系统用户) 是一对一的强关联关系。** 这种关系通过 ASP `Client` 表中的逻辑外键维护，数据一致性由 Repository 层的双写事务保证。
**ASP Client (Custom) and Xiaozhi SysUser (System User) are strongly correlated one-to-one.**  This relationship is maintained by the `XiaozhiUserID` logical foreign key stored in the ASP `Client` table, and data consistency is guaranteed by the dual-write transaction of the Repository layer.

## 2. 数据模型定义 (Model Layer)

### 2.1 ASP Client 模型
位于 `internal/model/manage/client.go`。
`Client` 结构体代表 ASP 系统中的客户实体。

```go
type Client struct {
    gorm.Model
    ClientUsername string `json:"client_username" ...`
    ClientPassword string `json:"-" ...`
    // ... 其他业务字段
    
    // 关键关联字段
    XiaozhiUserID  uint   `json:"xiaozhi_user_id" gorm:"not null;comment:客户关联的小智用户ID"`
}
```
*   **关联方式**: `XiaozhiUserID` 字段存储了对应 Xiaozhi 系统用户的 ID。

### 2.2 Xiaozhi User 模型
位于 `internal/model/xiaozhi/sys.go`。
`SysUser` 结构体代表 Xiaozhi 系统中的用户实体（通常存储在独立的数据库中）。

```go
type SysUser struct {
    ID         int64     `gorm:"primaryKey;type:bigint;comment:id" ...`
    Username   string    `gorm:"type:varchar(50);not null;uniqueIndex:uk_username;comment:用户名" ...`
    Password   *string   `gorm:"type:varchar(100);comment:密码" ...`
    Status     *int      `gorm:"type:tinyint;comment:状态  0：停用   1：正常" ...`
    // ... 元数据字段
}
```

## 3. 关联实现机制 (Repo Layer)

关联逻辑主要由 `internal/repo/client_repo.go` 中的 `ClientRepo` 实现。该层负责在进行业务操作时，同时维护两个数据库（ASP DB 和 Xiaozhi DB）的数据一致性。

### 3.1 创建流程 (Create)

当创建一个新的 ASP Client 时，系统执行以下步骤（事务保护）：

1.  **开启事务**: 分别开启 `aspTx` (ASP数据库) 和 `xiaozhiTx` (Xiaozhi数据库) 事务。
2.  **创建 Xiaozhi User**:
    *   生成唯一 ID (当前使用 `time.Now().UnixNano()`)。
    *   构建 `SysUser` 对象，同步 `Username` 和 `Password`。
    *   将其插入 Xiaozhi 数据库。
3.  **创建 ASP Client**:
    *   将上一步生成的 User ID 赋值给 `Client.XiaozhiUserID`。
    *   将 `Client` 对象插入 ASP 数据库。
4.  **提交事务**: 均成功则提交，否则回滚。

### 3.2 数据同步 (Synchronization)

`ClientRepo` 中的更新操作会同步修改两个系统的数据，确保状态一致：

| 操作 | Client (ASP) 变动 | SysUser (Xiaozhi) 同步变动 |
| :--- | :--- | :--- |
| **Enable (启用)** | `status` -> 1 | `status` -> 1 |
| **Disable (禁用)** | `status` -> 2 | `status` -> 0 (停用) |
| **SoftDelete (删除)** | 软删除记录 | `status` -> 0, `password` -> "Deleted" |
| **UpdatePassword** | 更新 `client_password` | 更新 `password` |
| **UpdateName** | 更新 `client_username` | 更新 `username` |

## 4. 总结

*   **身份映射**: 一个 ASP Client 本质上就是一个 Xiaozhi SysUser。
*   **凭证同步**: 所有的认证凭证（用户名、密码）在两端保持实时同步。
*   **状态联动**: 账户的生命周期（启用、禁用、删除）是联动的。
*   **数据流向**:  ASP 系统作为上游管理入口，驱动 Xiaozhi 系统用户数据的变更。
