# Buddy AI 管理系统

一个基于 Vue 3 的厂商管理后台系统，用于管理智能体配置。

## 📋 系统简介

Buddy AI 管理系统是面向厂商用户的后台系统，提供以下功能：

- 管理智能体配置
- 添加、编辑、删除智能体
- 查看智能体列表

## ✨ 功能特性

### 厂商管理后台

#### 智能体管理
- ✅ 智能体列表展示（卡片网格，每页8个，上四下四布局）
- ✅ 添加智能体（名称、音色类型、角色介绍）
- ✅ 编辑智能体信息
- ✅ 删除智能体（部分智能体支持删除）

#### 其他功能
- ✅ 分页显示
- ✅ 返回超级管理系统链接
- ✅ 退出登录

## 📚 文档

- **[使用文档](./USER_GUIDE.md)** - 详细的功能说明和操作指南
- 本文档 - 项目概述和开发说明

## 🚀 快速开始

### 前置要求

- Node.js 16.0 或更高版本
- npm 7.0+ 或 yarn 1.22+

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd BuddyAI-ms
   ```

2. **安装依赖**
   ```bash
   npm install
   ```

3. **启动开发服务器**
   ```bash
   npm run dev
   ```

4. **访问系统**
   - 厂商管理后台：http://localhost:3000/vendor/login

### 环境变量配置

项目支持通过环境变量配置不同环境的后端 API 地址。

#### 环境变量文件

- **`.env.development`** - 开发/测试环境配置（运行 `npm run dev` 时使用）
- **`.env.production`** - 生产环境配置（运行 `npm run build` 时使用）
- **`.env.example`** - 环境变量配置模板
- **`.env.local`** - 本地覆盖配置（不会被提交到 git，可覆盖任何环境）

#### 配置说明

环境变量文件示例：

**`.env.development`**（测试环境）：
```env
VITE_API_BASE_URL=http://192.168.110.68:8080/api/v1
```

**`.env.production`**（生产环境）：
```env
VITE_API_BASE_URL=http://134.175.172.63:8080/api/v1
```

**注意**：BuddyAI-ms 的 API baseURL 已包含 `/api/v1` 路径，因此环境变量也需要包含该路径。

#### 环境变量优先级

1. `.env.local`（最高优先级，本地覆盖）
2. `.env.[mode]`（如 `.env.development` 或 `.env.production`）
3. 代码中的默认值

### 构建生产版本

```bash
npm run build
```

构建产物将输出到 `dist` 目录。

**注意**：构建时会自动使用 `.env.production` 文件中的配置。

### 预览生产构建

```bash
npm run preview
```

### 部署说明

#### 1. 构建生产版本

```bash
# 确保 .env.production 文件已配置正确的生产环境 API 地址
npm run build
```

#### 2. 部署到服务器

将构建后的 `dist` 目录内容部署到 Web 服务器（如 Nginx、Apache 等）。

#### 3. 服务器配置示例（Nginx）

```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /path/to/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    # 静态资源缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
}
```

#### 4. 部署注意事项

- ✅ 确保 `.env.production` 文件中的 API 地址正确（包含 `/api/v1` 路径）
- ✅ 确保后端 API 服务可访问
- ✅ 检查跨域配置（CORS）
- ✅ 确保 Web 服务器配置了正确的路由重定向（SPA 应用需要）
- ✅ 检查 HTTPS 配置（如需要）

## 📁 项目结构

```
BuddyAI-ms/
├── src/
│   ├── components/              # 组件目录
│   │   └── vendor/             # 厂商管理后台组件
│   │       └── EditAgentModal.vue    # 编辑智能体弹窗
│   ├── views/                  # 页面视图
│   │   └── vendor/             # 厂商管理后台页面
│   │       ├── VendorLogin.vue        # 登录页
│   │       └── VendorDashboard.vue    # 主页面
│   ├── router/                 # 路由配置
│   │   └── index.js
│   ├── App.vue                 # 根组件
│   ├── main.js                 # 入口文件
│   └── style.css               # 全局样式
├── index.html                  # HTML 模板
├── package.json                # 项目配置
├── vite.config.js             # Vite 配置
├── README.md                   # 项目说明
└── USER_GUIDE.md              # 使用文档
```

## 🛣️ 路由说明

| 路径 | 说明 |
|------|------|
| `/` | 重定向到厂商管理后台登录页 |
| `/vendor/login` | 厂商管理后台登录页 |
| `/vendor/dashboard` | 厂商管理后台主页面 |

## 🛠️ 技术栈

- **Vue 3** - 渐进式 JavaScript 框架
- **Vue Router 4** - 官方路由管理器
- **Vite** - 下一代前端构建工具
- **原生 CSS** - 无 UI 框架依赖，轻量级实现

## 📝 开发说明

### 数据管理

当前版本使用**模拟数据**，所有数据存储在组件的 `ref` 中。实际部署时需要：

1. **连接后端 API**
   - 替换所有数据操作（增删改查）为 API 调用
   - 实现数据持久化

2. **实现认证系统**
   - 登录功能需要对接实际的认证 API
   - 实现 token 管理和路由守卫
   - 添加权限验证

3. **错误处理**
   - 添加 API 请求错误处理
   - 实现用户友好的错误提示

### 代码规范

- 使用 Vue 3 Composition API
- 组件采用 `<script setup>` 语法
- 样式使用 scoped CSS
- 遵循 Vue 3 最佳实践

### 扩展建议

- 添加状态管理（Pinia/Vuex）
- 集成 UI 组件库（如 Element Plus、Ant Design Vue）
- 添加国际化支持（i18n）
- 实现数据缓存和离线支持
- 添加单元测试和 E2E 测试

## ⚠️ 注意事项

1. **数据持久化**：当前所有数据仅存储在内存中，刷新页面会丢失
2. **认证机制**：登录功能为演示版本，需要实现真实的认证逻辑
3. **API 集成**：所有数据操作需要对接后端 API
4. **环境变量**：部署前必须配置 `.env.production` 文件，确保 API 地址正确（包含 `/api/v1` 路径）
5. **跨域问题**：如果前端和后端不在同一域名，需要配置后端 CORS
6. **路由模式**：生产环境部署时，确保 Web 服务器配置了正确的路由重定向（SPA 应用）

## 📄 许可证

[根据项目实际情况添加许可证信息]

## 👥 贡献

欢迎提交 Issue 和 Pull Request！

---

**详细使用说明请参考 [使用文档](./USER_GUIDE.md)**

