# Buddy AI - 智能玩具管理系统

> 🤖 **面向 AI 玩具厂商的一站式解决方案** - 从设备管理到智能体配置，从厂商后台到超级管理系统，完整的多租户 SaaS 平台

***

## 📋 项目简介

Buddy AI 是一个**全栈、多端、多角色**的智能玩具管理系统，为 AI 玩具厂商提供完整的设备管理、智能体配置、用户管理等能力。项目采用**前后端分离**架构，包含后端 Go 服务、多个前端管理系统和微信小程序，支持 Docker 容器化部署。

### 🎯 核心价值

- **🏢 多角色支持**：超级管理员、厂商管理员、终端用户三层权限体系
- **📱 多端覆盖**：Web 管理后台 + 移动配网应用 + 微信小程序
- **🔌 硬件集成**：支持 ESP32 设备配网、蓝牙/WiFi 配置、设备激活管理
- **🤖 AI 能力**：集成 LLM（大语言模型）、TTS 语音合成、智能体配置
- **☁️ 云原生**：Docker 容器化、Docker Compose 编排、CI/CD 自动化

***

## ✨ 核心功能

### 🏛️ 超级管理系统 (SPMS)

> 面向平台运营者，管理所有厂商和设备

- **厂商管理**：厂商账户创建、编辑、删除、批量操作
- **会员时长管理**：预设时长（3/6/12/24 个月）、自定义时长
- **设备管理**：设备列表查询、启用/禁用/激活、批量导入（Excel/CSV）
- **品牌管理**：管理厂商品牌信息
- **设备型号管理**：管理设备型号及其默认智能体
- **智能体审核**：审核厂商创建的智能体
- **会员权益管理**：配置厂商会员权益
- **语音管理**：管理 TTS 语音资源

### 💼 厂商管理后台 (MS)

> 面向厂商管理员，管理自己的智能体和设备

- **智能体管理**：创建、编辑、删除智能体（名称、音色、角色介绍）
- **设备管理**：管理厂商设备、批量导入
- **品牌管理**：管理自有品牌信息
- **设备型号管理**：管理自有设备型号
- **语音管理**：查看和使用可用语音资源

### 📱 移动配网客户端

> 面向终端用户，帮助设备连接 WiFi

- **设备搜索**：搜索可用的 Buddy AI 设备
- **WiFi 配置**：选择 WiFi 网络、输入密码
- **设备激活**：配置设备连接网络
- **状态反馈**：配网进度和结果展示

### 🛠️ 微信小程序

> 微信小程序版本的配网工具

- **蓝牙/WiFi 配网**：利用小程序能力进行设备配置
- **权限管理**：位置、蓝牙、WiFi 权限处理
- **原生体验**：小程序原生框架，流畅用户体验

***

## 🛠️ 技术栈

### 后端技术

| 技术         | 版本                      | 说明          |
| ---------- | ----------------------- | ----------- |
| **语言**     | Go 1.24.0               | 高性能后端服务     |
| **Web 框架** | Gin v1.11.0             | HTTP 服务和路由  |
| **ORM**    | GORM v1.31.1            | 数据库操作       |
| **数据库**    | MySQL 8.0               | 数据持久化       |
| **缓存**     | Redis 7.0               | 缓存和会话管理     |
| **认证**     | JWT (golang-jwt/jwt/v5) | Token 认证和鉴权 |
| **日志**     | Zap v1.27.1             | 高性能结构化日志    |
| **配置**     | Viper v1.21.0           | 配置文件管理      |
| **对象存储**   | 腾讯云 COS v0.7.72         | 文件上传和存储     |
| **LLM**    | go-openai v1.41.2       | 大语言模型集成     |
| **文档**     | Swaggo v1.16.6          | API 文档自动生成  |
| **限流**     | golang.org/x/time       | 请求限流        |
| **加密**     | golang.org/x/crypto     | 密码加密和安全     |

### 前端技术

| 技术           | 版本           | 说明              |
| ------------ | ------------ | --------------- |
| **框架**       | Vue 3        | Composition API |
| **路由**       | Vue Router 4 | 前端路由管理          |
| **构建工具**     | Vite         | 快速开发和构建         |
| **HTTP 客户端** | Axios        | 请求拦截和响应处理       |
| **样式**       | 原生 CSS       | 轻量级实现，无 UI 框架依赖 |
| **小程序**      | 微信小程序原生      | 小程序框架           |

### DevOps 技术

| 技术                 | 说明                         |
| ------------------ | -------------------------- |
| **Docker**         | 容器化部署                      |
| **Docker Compose** | 多容器编排（API + MySQL + Redis） |
| **GitHub Actions** | CI/CD 自动化（CI + CD 工作流）     |

***

## 📁 项目结构

```
Buddy-AI/
├── cmd/                        # 应用程序入口
│   └── api/
│       └── main.go             # 主程序：初始化并启动服务
├── deploy/                     # 部署相关文件
│   ├── Dockerfile              # Docker 构建文件
│   ├── docker-compose.yaml     # 本地开发环境编排
│   └── build_image.sh          # 镜像构建脚本
├── doc/                        # 项目文档
│   ├── model/                  # 模型定义文档
│   ├── plan/                   # 功能实现计划文档
│   ├── swagger/                # API 文档
│   ├── structure.md            # 项目结构说明
│   └── rule.md                 # 开发规范
├── frontend/                   # 前端项目目录
│   ├── BuddyAI-client/         # 移动配网客户端（Vue 3）
│   ├── BuddyAI-ms/             # 厂商管理后台（Vue 3）
│   ├── BuddyAI-spms/           # 超级管理系统（Vue 3）
│   └── buddyAI-wx-client/      # 配网微信小程序
├── internal/                   # 私有应用代码（核心业务逻辑）
│   ├── api/                    # 接口层 (Handler)
│   │   └── v1/                 # V1 版本接口
│   │       ├── admin/          # 管理后台接口
│   │       ├── client/         # 客户端接口
│   │       ├── manage/         # 厂商管理接口
│   │       ├── common/         # 通用接口
│   │       └── DTO/            # 数据传输对象
│   ├── config/                 # 配置结构体定义
│   ├── global/                 # 全局共享对象
│   ├── initialize/             # 初始化逻辑
│   ├── middleware/             # HTTP 中间件（JWT、CORS、限流等）
│   ├── model/                  # 数据模型
│   ├── repo/                   # 数据访问层
│   └── service/                # 业务逻辑层
├── pkg/                        # 公共库代码
│   ├── db/                     # 数据库封装
│   ├── jwt/                    # JWT 工具包
│   ├── logger/                 # 日志封装
│   └── redis/                  # Redis 封装
├── tests/                      # 测试文件
├── config.yaml                 # 运行配置
├── go.mod                      # 依赖管理
└── .github/workflows/          # GitHub Actions 配置
    ├── ci.yml                  # CI 工作流
    └── cd.yml                  # CD 工作流
```

***

## 🚀 快速开始

### 后端服务

#### 前置要求

- Go 1.24.0+
- MySQL 8.0+
- Redis 7.0+

#### 开发环境启动

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd Buddy-AI
   ```
2. **安装依赖**
   ```bash
   go mod download
   ```
3. **配置环境变量**
   ```bash
   cp config.example.yaml config.yaml
   # 编辑 config.yaml 配置数据库、Redis、JWT 等
   ```
4. **启动服务**
   ```bash
   go run cmd/api/main.go
   ```
5. **访问 API 文档**
   ```
   http://localhost:8080/swagger/index.html
   ```

#### Docker 部署

```bash
cd deploy
docker-compose up -d
```

服务将运行在 `http://localhost:8080`

***

### 前端项目

#### 厂商管理后台 (BuddyAI-ms)

```bash
cd frontend/BuddyAI-ms
npm install
npm run dev
# 访问 http://localhost:3000/vendor/login
```

#### 超级管理系统 (BuddyAI-spms)

```bash
cd frontend/BuddyAI-spms
npm install
npm run dev
# 访问 http://localhost:3000/login
```

#### 移动配网客户端 (BuddyAI-client)

```bash
cd frontend/BuddyAI-client
npm install
npm run dev
# 访问 http://localhost:3001
```

#### 微信小程序 (buddyAI-wx-client)

1. 打开微信开发者工具
2. 导入 `frontend/buddyAI-wx-client` 目录
3. 配置 AppID
4. 编译运行

***

## 🏗️ 架构设计

### 分层架构

```
┌─────────────────────────────────────────┐
│           API Layer (Handler)           │  HTTP 请求/响应
├─────────────────────────────────────────┤
│         Service Layer (Business)        │  业务逻辑
├─────────────────────────────────────────┤
│          Repo Layer (Data Access)       │  数据库操作
├─────────────────────────────────────────┤
│           Model Layer (Entity)          │  数据模型
└─────────────────────────────────────────┘
```

### 中间件体系

- **JWT 认证**：Token 生成、解析、黑名单管理
- **CORS**：跨域请求处理
- **限流**：基于令牌的请求限流
- **角色鉴权**：基于角色的权限控制
- **错误恢复**：全局 panic 恢复

### 多租户设计

```
超级管理员
    ├── 厂商 A
    │   ├── 品牌 A1
    │   ├── 品牌 A2
    │   └── 设备型号 A1-D1, A1-D2...
    └── 厂商 B
        ├── 品牌 B1
        └── 设备型号 B1-D1, B1-D2...
```

***

## 🔐 认证与授权

### JWT Token 流程

```
用户登录 → 生成 Token → 客户端存储 → 请求携带 Token → 中间件验证 → 业务处理
```

### 角色权限

| 角色        | 权限范围            |
| --------- | --------------- |
| **超级管理员** | 管理所有厂商、设备、智能体审核 |
| **厂商管理员** | 管理自己的智能体、设备、品牌  |
| **终端用户**  | 配置自己的设备、使用智能体   |

***

## 📊 核心业务模块

### 1. 设备管理

- **设备型号管理**：支持多品牌、多型号
- **设备激活**：MAC 地址、SN 码管理
- **批量导入**：Excel/CSV 文件解析、数据验证
- **设备状态**：启用、禁用、激活

### 2. 智能体管理

- **智能体模板**：预设智能体配置
- **厂商智能体**：厂商自定义智能体
- **审核机制**：超级管理员审核智能体
- **多模态配置**：名称、音色、角色介绍

### 3. 会员系统

- **会员时长**：预设时长、自定义时长
- **会员权益**：设备数量、智能体数量限制
- **权益管理**：超级管理员配置厂商权益

### 4. 语音管理

- **TTS 语音**：多语音提供者支持
- **语音同步**：自动同步额外语音
- **语音筛选**：按品牌、设备型号筛选

### 5. LLM 集成

- **多 LLM 支持**：支持多种大语言模型
- **限流控制**：基于中间件的请求限流
- **使用统计**：LLM 使用记录追踪

***

## 🌟 项目亮点

### 1. 完整的商业闭环

- **B2B2C 模式**：平台 → 厂商 → 用户
- **多租户 SaaS**：数据隔离、权限分级
- **会员体系**：时长管理、权益控制

### 2. 硬件 + 软件一体化

- **ESP32 设备支持**：真实的硬件配网场景
- **蓝牙/WiFi 配网**：多种配网方式
- **设备激活管理**：MAC 地址、SN 码追踪

### 3. AI 能力集成

- **LLM 大语言模型**：智能对话能力
- **TTS 语音合成**：多语音提供者
- **智能体配置**：角色、音色、对话逻辑

### 4. 工程化实践

- **分层架构**：清晰的职责划分
- **依赖注入**：解耦组件依赖
- **容器化部署**：Docker + Docker Compose
- **CI/CD**：GitHub Actions 自动化
- **API 文档**：Swagger 自动生成

### 5. 多端覆盖

- **Web 管理后台**：Vue 3 + Vite
- **移动客户端**：响应式设计
- **微信小程序**：原生小程序开发

***

## 📝 开发规范

### 代码规范

- 后端遵循 Go 标准代码规范
- 前端使用 Vue 3 Composition API
- 组件采用 `<script setup>` 语法
- 样式使用 scoped CSS

### Git 工作流

```
main (生产分支)
  └── develop (开发分支)
        └── feature/* (功能分支)
```

### API 设计

- RESTful 风格
- 统一响应格式
- Swagger 文档自动生成
- 版本控制（/api/v1）

***

## 🧪 测试

### 后端测试

```bash
go test ./tests/...
```

### 前端测试

```bash
npm run test
```

***

## 📦 部署

### 生产环境部署

1. **构建后端**
   ```bash
   cd deploy
   ./build_image.sh
   ```
2. **构建前端**
   ```bash
   cd frontend/BuddyAI-spms
   npm run build
   # 部署 dist 目录到 Web 服务器
   ```
3. **配置 Nginx**
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;
       root /path/to/dist;
       index index.html;

       location / {
           try_files $uri $uri/ /index.html;
       }

       location /api/ {
           proxy_pass http://backend:8080;
       }
   }
   ```

***

## 🔧 环境变量配置

### 后端配置示例

```yaml
server:
  port: 8080

database:
  host: localhost
  port: 3306
  user: root
  password: your_password
  dbname: xiaozhi_esp32_server

redis:
  host: localhost
  port: 6379

jwt:
  secret: your_secret_key
  expire: 72h
  issuer: buddy-ai

cos:
  bucket: your-bucket
  region: ap-guangzhou
  secret_id: your_secret_id
  secret_key: your_secret_key
```

### 前端环境变量

```env
# .env.development
VITE_API_BASE_URL=http://localhost:8080/api/v1

# .env.production
VITE_API_BASE_URL=http://your-production-domain.com/api/v1
```

***

## 📚 文档

- **[API 文档](http://localhost:8080/swagger/index.html)** - Swagger 自动生成的 API 文档
- **[项目结构](./doc/structure.md)** - 详细的目录结构说明
- **[开发规范](./doc/rule.md)** - 开发规范和最佳实践
- **[部署文档](./doc/deploy.md)** - 生产环境部署指南
- **[功能计划](./doc/plan/)** - 功能实现计划和设计文档

***

## 👥 团队与技术栈展示

### 后端技术能力

- ✅ Go 语言核心开发（Go 1.24.0）
- ✅ Gin Web 框架与中间件开发
- ✅ GORM ORM 与数据库设计
- ✅ Redis 缓存与会话管理
- ✅ JWT 认证与授权
- ✅ Docker 容器化部署
- ✅ RESTful API 设计
- ✅ Swagger API 文档

### 前端技术能力

- ✅ Vue 3 Composition API
- ✅ Vue Router 4 路由管理
- ✅ Vite 构建工具
- ✅ Axios 请求封装
- ✅ 响应式设计
- ✅ 微信小程序开发
- ✅ 多端适配

### 架构设计能力

- ✅ 分层架构设计
- ✅ 依赖注入
- ✅ 多租户 SaaS 架构
- ✅ 中间件体系
- ✅ 容器化编排
- ✅ CI/CD 自动化

***

## 📄 许可证

MIT License

***

## 🙏 致谢

感谢以下开源项目：

- [Gin](https://github.com/gin-gonic/gin)
- [GORM](https://github.com/go-gorm/gorm)
- [Vue 3](https://vuejs.org/)
- [Vite](https://vitejs.dev/)

***

**🤖 Buddy AI - 让 AI 玩具更智能！**
