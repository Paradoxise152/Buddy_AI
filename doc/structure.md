# ASP 项目结构说明

本项目遵循 **Standard Go Project Layout** 规范，采用分层架构设计，确保代码的高内聚、低耦合以及良好的可维护性。

## 核心设计理念

1.  **分层架构**：将系统划分为 API 层、Service 层、Repo 层和 Model 层，各层职责单一。
    *   **API 层 (`internal/api`)**：处理 HTTP 请求/响应，参数校验。
    *   **Service 层 (`internal/service`)**：核心业务逻辑封装。
    *   **Repo 层 (`internal/repo`)**：数据持久化操作。
    *   **Model 层 (`internal/model`)**：数据实体定义。
2.  **依赖注入**：通过 `cmd/api/main.go` 进行依赖注入，实现各组件的解耦。
3.  **内部可见性 (`internal`)**：使用 Go 的 `internal` 目录特性，强制隔离私有代码，防止外部错误引用。

## 详细目录结构

```text
ASP/
├── cmd/                        # 应用程序入口
│   └── api/
│       └── main.go             # 主程序：负责组件初始化、依赖注入和服务启动
├── deploy/                     # 部署相关文件
│   ├── Dockerfile              # Docker 构建文件
│   └── docker-compose.yaml     # 本地开发环境编排
├── doc/                        # 项目文档
│   ├── model/                  # 模型定义文档
│   ├── deploy.md               # 部署文档
│   ├── rule.md                 # 开发规范
│   └── structure.md            # 项目结构说明（本文档）
├── internal/                   # 私有应用代码（不可被外部项目导入）
│   ├── api/                    # 接口层 (Handler)
│   │   └── v1/                 # V1 版本接口实现
│   │       ├── admin.go        # 管理后台接口
│   │       └── DTO/            # 数据传输对象 (Data Transfer Object)
│   │           ├── common/     # 通用DTO（分页等）
│   │           ├── request/    # 请求结构
│   │           └── response/   # 响应结构
│   ├── config/                 # 配置结构体定义
│   ├── global/                 # 全局共享对象 (DB, Redis, Logger, Config 等)
│   ├── initialize/             # 初始化逻辑 (Gorm, Redis, Router, Zap, JWT 等)
│   │   ├── config.go
│   │   ├── gorm.go
│   │   ├── jwt.go
│   │   ├── logger.go
│   │   ├── redis.go
│   │   └── router.go
│   ├── middleware/             # HTTP 中间件
│   │   └── jwt.go              # JWT 认证
│   ├── model/                  # 数据模型 (Entity)
│   │   ├── common/             # 通用模型（分页等）
│   │   ├── manage/             # 管理后台相关模型
│   │   └── xiaozhi/            # 小智系统迁移模型
│   ├── repo/                   # 数据访问层 (Repository)
│   ├── router/                 # 路由定义（如 admin.go）
│   └── service/                # 业务逻辑层 (Service，按领域划分子包)
├── pkg/                        # 公共库代码 (可被外部项目使用)
│   ├── db/                     # 数据库封装 (GORM)
│   ├── jwt/                    # JWT 工具包
│   ├── logger/                 # 日志封装 (Zap)
│   └── redis/                  # Redis 封装
├── tests/                      # 测试文件（含仓储层单元测试）
│   ├── init_test.go
│   ├── run_test.go
│   └── repo/                   # 仓储层测试
│       ├── user_repo_test.go
│       ├── brand_repo_test.go
│       └── ...                 # 其他 Repo 测试
├── config.yaml                 # 运行配置
├── config.example.yaml         # 示例配置（本地开发参考）
├── go.mod                      # 依赖管理
└── go.sum
```

## 各层职责详解

### 1. `cmd/`
应用程序的入口。
-   **`cmd/api/main.go`**: 整个程序的起点。它不应该包含业务逻辑，只负责：
    -   加载配置。
    -   初始化基础设施（Database, Redis, Logger）。
    -   组装各层依赖（Repo -> Service -> API）。
    -   启动 Web 服务器。

### 2. `internal/`
项目的核心代码，Go 编译器会限制非本项目代码导入此目录下的包。

-   **`api/` (Presentation Layer)**:
    -   负责处理 HTTP 请求和响应。
    -   解析请求参数（Query, Body, Header）。
    -   **DTO (Data Transfer Object)**: 定义 API 请求和响应的数据结构。
    -   进行基本的参数校验。
    -   调用 Service 层处理业务。
    -   返回统一格式的 JSON 响应。

-   **`service/` (Business Logic Layer)**:
    -   包含核心业务逻辑。
    -   负责事务控制。
    -   调用 Repo 层进行数据存取。
    -   不直接处理 HTTP 请求/响应，保持与传输层解耦。

-   **`repo/` (Data Access Layer)**:
    -   负责与数据库交互。
    -   实现 CRUD 操作。
    -   屏蔽底层存储细节（MySQL, Redis 等）。

-   **`model/`**:
    -   定义与数据库表映射的结构体（GORM Tags）。

-   **`router/`**:
    -   注册 Gin 路由。
    -   绑定 Middleware。
    -   映射 URL 到具体的 API Handler。

-   **`initialize/`**:
    -   包含各组件的初始化函数，如 `InitGorm`, `InitRedis`, `InitLogger`。
    -   保持 `main.go` 简洁。

-   **`global/`**:
    -   定义全局变量，如 `global.DB`, `global.Redis`。
    -   方便在无法依赖注入的地方（如工具函数）使用基础设施。

### 3. `pkg/`
通用的工具库，设计为**与具体业务逻辑解耦**，可以被其他项目复用。
-   **`db/`**: 数据库连接的封装。
-   **`jwt/`**: JWT 令牌生成与解析。
-   **`logger/`**: 日志库的封装。
-   **`redis/`**: Redis 客户端的封装。

## 开发流程建议

1.  **定义模型 (`internal/model`)**: 确定数据库表结构和实体字段。
2.  **定义 Repo 接口与实现 (`internal/repo`)**: 编写数据访问方法。
3.  **定义 Service 接口与实现 (`internal/service`)**: 编写业务逻辑，调用 Repo。
4.  **定义 API (`internal/api`)**: 编写 HTTP 处理函数，调用 Service。
5.  **注册路由 (`internal/router`)**: 将 API 挂载到路由上。
6.  **依赖注入 (`cmd/api/main.go`)**: 将新的 Repo, Service, API 串联起来。
