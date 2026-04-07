# Docker 部署指南

本文档详细说明了如何使用 Docker 和 Docker Compose 部署本项目。

## 1. 环境准备

在开始之前，请确保你的开发环境已安装：

- [Docker Engine](https://docs.docker.com/engine/install/) (20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (v2.0+)

## 2. 部署文件结构

部署相关文件位于项目的 `deploy/` 目录下：

```text
deploy/
├── Dockerfile              # 应用镜像构建文件（多阶段构建，包含构建缓存）
└── docker-compose.yaml     # 服务编排文件（API + MySQL + Redis）
```

## 3. 快速开始

### 0. 生成 Swagger 文档（首次或接口有变更时）

在启动 Docker 服务之前，先在项目根目录生成最新的 Swagger 文档：

```bash
swag init -g cmd/api/main.go --parseInternal --parseDependency -o doc/swagger
```

此步骤确保：
1. `doc/swagger/swagger.json` 与 `swagger.yaml` 始终是最新的，方便在 Apifox 中导入。
2. Docker 镜像在构建时可以直接使用已生成的文档文件。

### 启动所有服务

在项目根目录下执行以下命令：

```bash
# 启用 BuildKit 以利用构建缓存加速构建
DOCKER_BUILDKIT=1 docker-compose -f deploy/docker-compose.yaml up --build -d
```

该命令将：
1. 构建 Go 应用镜像（首次构建需下载依赖，后续构建利用缓存会非常快）。
2. 启动 MySQL 8.0 和 Redis 7.0 容器。
   - MySQL 容器会自动创建名为 `xiaozhi_esp32_server` 的数据库。
3. 等待数据库和 Redis 就绪后启动 API 服务。

### 查看运行状态

```bash
docker-compose -f deploy/docker-compose.yaml ps
```

### 查看服务日志

```bash
# 查看所有服务日志
docker-compose -f deploy/docker-compose.yaml logs -f

# 仅查看 API 服务日志
docker-compose -f deploy/docker-compose.yaml logs -f api
```

### 停止并清理服务

```bash
docker-compose -f deploy/docker-compose.yaml down
```

## 4. 服务架构

启动后的服务集群包含以下组件：

| 服务名称 | 容器名称 | 端口映射 | 说明 |
| :--- | :--- | :--- | :--- |
| **api** | `asp_api` | `8080:8080` | Go 后端核心服务 |
| **mysql** | `xiaozhi_esp32_server_mysql` | `3306:3306` | MySQL 数据库服务 |
| **redis** | `asp_redis` | `6379:6379` | Redis 缓存服务 |

所有服务运行在独立的 Docker 网络 `asp-network` 中，通过容器名称（`mysql`, `redis`）相互访问。

## 5. 配置说明

### 配置文件与环境变量

Docker 部署采用了**配置文件 + 环境变量覆盖**的策略：

1. **基础配置**：镜像中包含 `config.yaml`，提供默认配置。
2. **环境覆盖**：`docker-compose.yaml` 中的 `environment` 部分会覆盖关键配置，确保应用能连接到容器网络中的数据库和 Redis。

```yaml
# docker-compose.yaml 示例
environment:
  - SERVER_PORT=8080
  - DATABASE_HOST=mysql      # 指向 mysql 容器名
  - REDIS_HOST=redis         # 指向 redis 容器名
```

### 构建缓存

`Dockerfile` 配置了 BuildKit 缓存挂载：
- `/go/pkg/mod`: 缓存 Go 模块依赖。
- `/root/.cache/go-build`: 缓存 Go 编译中间产物。

这意味着只要 `go.mod` 没有变化，重复构建时将直接复用依赖，无需重新下载。

# Swagger 文档

- 使用下述命令在项目根目录生成 Swagger 文档（建议在每次接口有改动时执行一次）：

```bash
swag init -g cmd/api/main.go --parseInternal --parseDependency -o doc/swagger
```

- 访问 `http://localhost:8080/swagger/index.html` 查看 API 文档。
- 在 Apifox 中使用 `http://localhost:8080/swagger/doc.json` 导入 API 文档。
