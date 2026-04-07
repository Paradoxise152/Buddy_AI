# Buddy AI 移动客户端

Buddy AI 玩具配网移动客户端应用，用于帮助用户配置 Buddy AI 设备连接到 WiFi 网络。

## 📋 功能特性

### 配网流程

1. **配网首页** - 显示配网说明和前置条件
2. **设备搜索** - 搜索可用的 Buddy AI 设备
3. **设备选择** - 选择要配置的设备
4. **WiFi 网络选择** - 选择要连接的 WiFi 网络
5. **WiFi 密码输入** - 输入 WiFi 密码
6. **设备配置** - 配置设备连接到网络
7. **配置成功** - 显示配置成功信息

### 错误处理

- 设备连接失败提示
- WiFi 连接失败提示
- 无设备可连接提示

## 🚀 快速开始

### 前置要求

- Node.js 16.0 或更高版本
- npm 7.0+ 或 yarn 1.22+

### 安装步骤

1. **进入项目目录**
   ```bash
   cd BuddyAI-client
   ```

2. **安装依赖**
   ```bash
   npm install
   ```

3. **启动开发服务器**
   ```bash
   npm run dev
   ```

4. **访问应用**
   - 开发服务器：http://localhost:3001
   - 在移动设备上访问（确保设备与开发机在同一网络）

### 构建生产版本

```bash
npm run build
```

构建产物将输出到 `dist` 目录。

### 预览生产构建

```bash
npm run preview
```

## 📁 项目结构

```
BuddyAI-client/
├── src/
│   ├── components/              # 组件目录
│   │   └── ErrorDialog.vue     # 错误对话框组件
│   ├── views/                  # 页面视图
│   │   ├── NetworkConfig.vue   # 配网首页
│   │   ├── DeviceSearch.vue    # 设备搜索页面
│   │   ├── DeviceSelect.vue    # 设备选择页面
│   │   ├── WifiSelect.vue      # WiFi 网络选择页面
│   │   ├── WifiPassword.vue    # WiFi 密码输入页面
│   │   ├── Configuring.vue    # 配置中页面
│   │   └── ConfigSuccess.vue  # 配置成功页面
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
| `/` | 重定向到配网首页 |
| `/network-config` | 配网首页 |
| `/device-search` | 设备搜索页面 |
| `/device-select` | 设备选择页面 |
| `/wifi-select` | WiFi 网络选择页面 |
| `/wifi-password` | WiFi 密码输入页面 |
| `/configuring` | 配置中页面 |
| `/config-success` | 配置成功页面 |

## 🛠️ 技术栈

- **Vue 3** - 渐进式 JavaScript 框架
- **Vue Router 4** - 官方路由管理器
- **Vite** - 下一代前端构建工具
- **原生 CSS** - 无 UI 框架依赖，轻量级实现

## 📱 移动端适配

- 响应式设计，适配各种移动设备屏幕
- 触摸友好的交互设计
- 移动端优化的样式和布局

## 📝 开发说明

### 数据管理

当前版本使用**模拟数据**，所有数据操作都是模拟的。实际部署时需要：

1. **连接后端 API**
   - 实现真实的设备搜索功能
   - 实现真实的 WiFi 网络扫描
   - 实现真实的设备配网功能

2. **实现蓝牙连接**
   - 集成蓝牙 API 进行设备发现
   - 实现设备通信协议

3. **实现 WiFi 配置**
   - 集成 WiFi 配置 API
   - 实现密码验证和连接

### 代码规范

- 使用 Vue 3 Composition API
- 组件采用 `<script setup>` 语法
- 样式使用 scoped CSS
- 遵循 Vue 3 最佳实践

## ⚠️ 注意事项

1. **模拟功能**：当前所有功能都是模拟的，需要对接真实的硬件 API
2. **移动端测试**：建议在真实移动设备上测试，确保触摸交互正常
3. **蓝牙权限**：实际部署时需要处理蓝牙、WiFi、定位等权限请求
4. **生产环境**：部署前需要配置环境变量和 API 地址

## 📄 许可证

[根据项目实际情况添加许可证信息]

## 👥 贡献

欢迎提交 Issue 和 Pull Request！

