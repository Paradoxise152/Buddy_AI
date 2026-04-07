# Buddy AI 超级管理系统 (SPMS)

Buddy AI 超级管理系统 - 面向官方开发者的管理后台，用于管理厂商账户信息。

## 📋 系统简介

这是一个独立的超级管理系统，专门用于：

- 管理厂商账户信息
- 控制厂商权限和状态
- 查看和管理厂商数据
- 批量操作厂商账户

## ✨ 功能特性

### 厂商管理
- ✅ 厂商信息列表查看（表格形式）
- ✅ 添加新厂商（支持预设和自定义会员时长）
- ✅ 编辑厂商信息（厂商ID不可修改）
- ✅ 删除厂商（支持批量删除）
- ✅ 搜索厂商（按厂商ID搜索）
- ✅ 密码显示/隐藏切换（固定列宽，无布局跳动）

### 会员时长管理
- ✅ 预设时长（3/6/12/24个月）：自动计算结束日期
- ✅ 自定义时长：自由选择开始和结束日期
- ✅ 智能日期计算：选择开始日期后自动计算结束日期

### 批量操作
- ✅ 全选/取消全选
- ✅ 批量启用厂商
- ✅ 批量禁用厂商
- ✅ 批量删除厂商

### 设备管理
- ✅ 设备列表查看（按设备类型筛选）
- ✅ 设备查询（按 MAC 地址或 SN 码）
- ✅ 设备启用/禁用/激活操作
- ✅ 批量设备操作（启用、禁用、激活）
- ✅ 批量导入设备（支持 Excel/CSV 文件）

### 其他功能
- ✅ 分页显示
- ✅ 退出登录

## 🚀 快速开始

### 前置要求

- Node.js 16.0 或更高版本
- npm 7.0+ 或 yarn 1.22+

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd BuddyAI-spms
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
   - 登录页面：http://localhost:3000/login
   - 主页面：http://localhost:3000/dashboard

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
VITE_API_BASE_URL=http://192.168.110.68:8080
```

**`.env.production`**（生产环境）：
```env
VITE_API_BASE_URL=http://134.175.172.63:8080
```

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

- ✅ 确保 `.env.production` 文件中的 API 地址正确
- ✅ 确保后端 API 服务可访问
- ✅ 检查跨域配置（CORS）
- ✅ 确保 Web 服务器配置了正确的路由重定向（SPA 应用需要）
- ✅ 检查 HTTPS 配置（如需要）

## 📁 项目结构

```
BuddyAI-spms/
├── src/
│   ├── components/              # 组件目录
│   │   └── super/              # 超级管理系统组件
│   │       └── AddVendorModal.vue    # 添加/编辑厂商弹窗
│   ├── views/                  # 页面视图
│   │   └── super/              # 超级管理系统页面
│   │       ├── SuperLogin.vue         # 登录页
│   │       └── SuperDashboard.vue     # 主页面
│   ├── router/                 # 路由配置
│   │   └── index.js
│   ├── App.vue                 # 根组件
│   ├── main.js                 # 入口文件
│   └── style.css               # 全局样式
├── index.html                  # HTML 模板
├── package.json                # 项目配置
├── vite.config.js              # Vite 配置
└── README.md                   # 项目说明
```

## 🛣️ 路由说明

| 路径 | 说明 |
|------|------|
| `/` | 重定向到登录页 |
| `/login` | 登录页 |
| `/dashboard` | 主页面 |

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

## 📤 设备批量导入

系统支持通过 Excel 或 CSV 文件批量导入设备。在设备列表页面点击"批量导入"按钮即可上传文件。

### 导入文件格式

#### 支持的文件格式
- Excel 文件：`.xlsx`、`.xls`
- CSV 文件：`.csv`
- 文件大小限制：最大 10MB

#### Excel/CSV 文件格式说明

**表头字段（第一行）**

| 字段名 | 必填 | 说明 | 示例值 | 支持的别名 |
|--------|------|------|--------|-----------|
| `board` | ✅ 是 | 主板型号 | `esp32-s3` | 主板、主板型号 |
| `mac_address` | ✅ 是 | MAC 地址 | `00:11:22:33:44:55` | mac、mac地址、mac 地址 |
| `name` | ✅ 是 | 设备名称 | `Living Room Device` | 名称、设备名称、设备名 |
| `sn` | ✅ 是 | 序列号 | `SN12345678` | 序列号、serial number、serial |
| `is_activated` | ❌ 否 | 是否激活 | `false` | activated、激活、是否激活 |

**数据行示例**

| board | mac_address | name | sn | is_activated |
|-------|-------------|------|-----|--------------|
| esp32-s3 | 00:11:22:33:44:25 | Living Room Device | SN1234522678 | false |
| esp32-s3 | 00:11:22:33:44:55 | Bedroom Device | SN12345678 | true |
| esp32-s3 | 00:11:22:33:44:66 | Kitchen Device | SN12345679 | false |

#### 字段说明

1. **board（主板型号）**
   - 类型：字符串
   - 必填：是
   - 说明：设备的主板型号，如 `esp32-s3`

2. **mac_address（MAC 地址）**
   - 类型：字符串
   - 必填：是
   - 说明：设备的 MAC 地址，格式如 `00:11:22:33:44:55`
   - 注意：MAC 地址必须唯一，重复的 MAC 地址会导致导入失败

3. **name（设备名称）**
   - 类型：字符串
   - 必填：是
   - 说明：设备的显示名称

4. **sn（序列号）**
   - 类型：字符串
   - 必填：是
   - 说明：设备的序列号
   - 注意：序列号必须唯一，重复的序列号会导致导入失败

5. **is_activated（是否激活）**
   - 类型：布尔值
   - 必填：否（默认为 `false`）
   - 说明：设备是否已激活
   - 支持的值：
     - `true`、`1`、`是`、`yes` → 已激活
     - `false`、`0`、`否`、`no` → 未激活（默认）

#### 注意事项

1. **设备类型 ID**：导入时会自动使用当前选择的设备类型 ID，无需在文件中指定
2. **表头识别**：系统支持多种表头名称变体，如 `mac_address`、`mac`、`mac地址` 等
3. **数据验证**：
   - 必填字段（board、mac_address、name、sn）不能为空
   - 空行会被自动跳过
   - 不完整的数据行会被跳过
4. **导入结果**：
   - 成功导入的设备会显示成功数量
   - 失败导入的设备会显示失败原因
   - 可以查看失败详情并导出为 Excel 文件
5. **文件要求**：
   - 第一行必须是表头
   - 至少需要一行数据
   - 文件编码建议使用 UTF-8（CSV 文件）

#### 导入流程

1. 在设备列表页面，点击"批量导入"按钮
2. 选择 Excel 或 CSV 文件
3. 系统自动解析文件内容
4. 验证数据格式和必填字段
5. 调用导入接口
6. 显示导入结果：
   - 成功数量
   - 失败数量（如有）
   - 失败详情（可查看、复制 JSON、导出 Excel）

#### 常见错误

| 错误信息 | 原因 | 解决方法 |
|---------|------|---------|
| 缺少必填字段 | 表头中缺少必填字段 | 确保表头包含 board、mac_address、name、sn |
| device mac already exists | MAC 地址已存在 | 检查并修改重复的 MAC 地址 |
| duplicate mac_address in request | 导入文件中 MAC 地址重复 | 确保文件中每行的 MAC 地址唯一 |
| duplicate sn in request | 导入文件中序列号重复 | 确保文件中每行的序列号唯一 |

## ⚠️ 注意事项

1. **数据持久化**：当前所有数据仅存储在内存中，刷新页面会丢失
2. **认证机制**：登录功能为演示版本，需要实现真实的认证逻辑
3. **API 集成**：所有数据操作需要对接后端 API
4. **环境变量**：部署前必须配置 `.env.production` 文件，确保 API 地址正确
5. **跨域问题**：如果前端和后端不在同一域名，需要配置后端 CORS
6. **路由模式**：生产环境部署时，确保 Web 服务器配置了正确的路由重定向（SPA 应用）
7. **设备导入**：批量导入设备时，确保文件格式正确，MAC 地址和序列号唯一

## 📄 许可证

[根据项目实际情况添加许可证信息]

## 👥 贡献

欢迎提交 Issue 和 Pull Request！

---

**注意**：本项目是从 BuddyAI-ms 项目中分离出来的超级管理系统独立版本。

