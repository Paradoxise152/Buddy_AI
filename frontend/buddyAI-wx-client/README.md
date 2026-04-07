# Buddy AI 配网微信小程序

Buddy AI 玩具配网微信小程序，用于帮助用户配置 Buddy AI 设备连接到 WiFi 网络。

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

- 微信开发者工具（最新版本）
- 微信小程序账号（AppID）

### 安装步骤

1. **打开微信开发者工具**
   - 下载并安装 [微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)

2. **导入项目**
   - 打开微信开发者工具
   - 选择"导入项目"
   - 选择 `buddyAI-wx-client` 目录
   - 填写 AppID（测试可以使用测试号）

3. **配置项目**
   - 在 `project.config.json` 中修改 `appid` 为你的小程序 AppID
   - 如需使用蓝牙、WiFi、定位等功能，需要在 `app.json` 中配置相应权限

4. **运行项目**
   - 点击"编译"按钮
   - 在模拟器或真机上预览

## 📁 项目结构

```
buddyAI-wx-client/
├── app.js                 # 小程序入口文件
├── app.json               # 全局配置
├── app.wxss               # 全局样式
├── project.config.json    # 项目配置
├── sitemap.json           # 站点地图配置
├── pages/                 # 页面目录
│   ├── network-config/    # 配网首页
│   ├── device-search/     # 设备搜索页面
│   ├── device-select/      # 设备选择页面
│   ├── wifi-select/        # WiFi 网络选择页面
│   ├── wifi-password/      # WiFi 密码输入页面
│   ├── configuring/        # 配置中页面
│   └── config-success/     # 配置成功页面
├── components/             # 组件目录
│   └── error-dialog/      # 错误对话框组件
└── static/                # 静态资源目录
    └── icons/              # 图标文件
```

## 🛣️ 页面说明

| 页面 | 路径 | 说明 |
|------|------|------|
| 配网首页 | `/pages/network-config/network-config` | 显示配网说明和搜索按钮 |
| 设备搜索 | `/pages/device-search/device-search` | 搜索可用设备 |
| 设备选择 | `/pages/device-select/device-select` | 选择要配置的设备 |
| WiFi选择 | `/pages/wifi-select/wifi-select` | 选择 WiFi 网络 |
| WiFi密码 | `/pages/wifi-password/wifi-password` | 输入 WiFi 密码 |
| 配置中 | `/pages/configuring/configuring` | 显示配置进度 |
| 配置成功 | `/pages/config-success/config-success` | 显示配置成功信息 |

## 🛠️ 技术栈

- **微信小程序原生框架** - 使用微信小程序官方框架
- **原生 JavaScript** - 无第三方框架依赖
- **原生 CSS** - 使用 rpx 响应式单位

## 📝 开发说明

### 数据管理

当前版本使用**模拟数据**，所有数据操作都是模拟的。实际部署时需要：

1. **连接后端 API**
   - 使用 `wx.request` 实现真实的设备搜索功能
   - 实现真实的 WiFi 网络扫描
   - 实现真实的设备配网功能

2. **实现蓝牙连接**
   - 使用 `wx.openBluetoothAdapter` 初始化蓝牙适配器
   - 使用 `wx.startBluetoothDevicesDiscovery` 搜索设备
   - 实现设备通信协议

3. **实现 WiFi 配置**
   - 使用 `wx.startWifi` 初始化 WiFi
   - 使用 `wx.getWifiList` 获取 WiFi 列表
   - 使用 `wx.connectWifi` 连接 WiFi

### 权限配置

在 `app.json` 中添加所需权限：

```json
{
  "permission": {
    "scope.userLocation": {
      "desc": "你的位置信息将用于设备配网"
    }
  },
  "requiredPrivateInfos": [
    "getLocation"
  ]
}
```

### 代码规范

- 使用微信小程序原生语法
- 页面使用 `.wxml`、`.wxss`、`.js`、`.json` 四文件结构
- 组件使用 Component 构造器
- 样式使用 rpx 响应式单位

## ⚠️ 注意事项

1. **图标资源**：需要准备以下图标文件放在 `static/icons/` 目录：
   - `wifi.png` - WiFi 图标
   - `wifi-small.png` - 小 WiFi 图标
   - `bluetooth.png` - 蓝牙图标
   - `location.png` - 定位图标
   - `device.png` - 设备图标
   - `check.png` - 选中图标
   - `empty.png` - 空状态图标
   - `error.png` - 错误图标
   - `close.png` - 关闭图标
   - `eye-open.png` - 显示密码图标
   - `eye-close.png` - 隐藏密码图标
   - `success.png` - 成功图标

2. **模拟功能**：当前所有功能都是模拟的，需要对接真实的硬件 API

3. **真机测试**：建议在真实设备上测试，确保蓝牙、WiFi、定位等功能正常

4. **AppID 配置**：需要在 `project.config.json` 中配置正确的 AppID

5. **发布前检查**：
   - 检查所有图标资源是否存在
   - 测试所有页面跳转流程
   - 测试错误处理逻辑
   - 配置正确的权限

## 📄 许可证

[根据项目实际情况添加许可证信息]

## 👥 贡献

欢迎提交 Issue 和 Pull Request！

