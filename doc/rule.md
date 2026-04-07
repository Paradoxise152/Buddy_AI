# Go 后端开发规范（Model/Repo/Service/API）
## 1. 核心设计原则
- 依赖倒置：高层依赖抽象（接口），而非底层实现
- 单一职责：每层仅处理自身核心逻辑，不跨职责
- 接口隔离：接口仅包含必要方法，避免胖接口
- 上下文传递：所有数据/业务操作必须传递`context.Context`
- 文档优先：实施前将文档放在上下文中，完成实施/修改后及时更新文档。

## 2. 目录结构规范
```
project/
├── internal/
│   ├── model/            // 数据模型层
│   ├── repo/             // 仓储层（接口+实现同文件）
│   ├── service/          // 服务层（接口+实现同文件，按领域分包）
│   └── api/              // 接口层（HTTP Handler）
├── pkg/                  // 公共工具包（如响应、数据库连接）
└── cmd/api/main.go       // 程序入口（依赖注入）
```

## 3. 各层实现规范
### 3.1 Model层
- 职责：定义实体结构体、常量/枚举，仅包含轻量数据处理方法（如密码加密）
- 规范：无业务逻辑、无外部依赖；敏感字段（如密码）响应时隐藏
- 示例：
  ```go
  type User struct {
      ID       uint64 `gorm:"primaryKey" json:"id"`
      Username string `gorm:"uniqueIndex" json:"username"`
      Password string `gorm:"not null" json:"-"` // 响应隐藏
  }
  // 仅定义数据处理方法，如HashPassword()
  ```

### 3.2 Repo层（接口与实现同文件）
- 职责：仅处理数据访问（CRUD），无业务逻辑
- 规范：
  - 文件名：`xxx_repo.go`（如`user_repo.go`）
  - 接口名：大驼峰+Repo（如`UserRepo`）
  - 方法签名包含`ctx context.Context`
  - 实现结构体私有（小写开头，如`userRepo`）
  - 构造函数：`NewXxxRepo(依赖) XxxRepo`（如`NewUserRepo(db *gorm.DB) UserRepo`）
  - **接口定义与实现代码放在同一个文件中**，不再拆分为`_mysql.go`等单独文件，减少文件数量，便于维护。

### 3.3 Service层（接口+实现同文件）
- 职责：封装核心业务逻辑（参数校验、规则判断、事务）
- 规范：
  - 文件名：`xxx_service.go`（如`admin_service.go`）
  - 接口名：大驼峰+Service（如`AdminUserService`）
  - 实现结构体私有（小写开头，如`adminUserService`）
  - 构造函数：`NewXxxService(repo依赖) XxxService`（如`NewAdminUserService(repo repo.AdminUserRepository) AdminUserService`）
  - 依赖Repo层接口（非实现）

### 3.4 API层
- 职责：解析HTTP参数、调用Service接口、返回统一响应
- 规范：无业务逻辑；参数校验使用binding标签；依赖Service层接口；返回统一响应格式
- 组织：按版本划分（如`internal/api/v1`），DTO按`request/response/common`分类

## 4. 命名规范
- 包名：小写简洁（model/repo/service/controller）
- 接口名：`XxxRepo`/`XxxService`（大驼峰）
- 实现结构体：小写开头（私有，如`userRepoMysql`/`userServiceImpl`）
- 构造函数：`NewXxxRepo/XxxService`（如`NewUserRepoMysql`/`NewUserService`）

## 5. 依赖注入规范
- 入口文件（`cmd/api/main.go`）完成依赖注入：
  1. 初始化基础组件（数据库、Redis、Logger、JWT、配置）
  2. 创建Repo实现 → 注入Service实现 → 挂载API路由
  3. 示例：
     ```go
     db := initialize.InitGorm()
     rdb := initialize.InitRedis()
     lg := initialize.InitLogger()
     ar := repo.NewUserRepo(db, db /* 或 xiaozhiDB */)
     as := service.NewAdminUserService(ar)
     router := initialize.InitRouter()
     // 在 internal/router 中注册路由并绑定 handler
     ```

## 6. 错误处理规范
- 错误信息包含上下文（如“创建用户失败：xxx”）
- 前端不返回原始数据库错误，封装为友好提示
- 所有错误需显式处理，禁止忽略

## 核心总结
1. 分层职责：Model（数据）→ Repo（数据访问）→ Service（业务）→ API（请求处理）
2. 接口依赖：上层依赖Repo/Service接口，解耦实现
3. 依赖注入：入口初始化与路由注册，便于扩展与测试
