# API 接口模块使用说明

## 概述

本模块提供了基于 Swagger 文档生成的集中式 API 接口，便于在 Vue 组件中调用后端接口。

## 快速开始

### 1. 环境变量配置

创建 `.env.local` 文件（参考 `.env.example`）：

```env
VITE_API_BASE_URL=http://localhost:8080
```

### 2. 在组件中使用

#### 方式一：按模块导入（推荐）

```javascript
import { adminApi, clientApi, brandApi } from '@/api'

// 登录
const handleLogin = async () => {
  try {
    const response = await adminApi.login({
      username: 'admin',
      password: '123456'
    })
    console.log('登录成功:', response)
    // response: { token: '...', user: {...} }
  } catch (error) {
    console.error('登录失败:', error.message)
  }
}

// 获取客户列表
const loadClients = async () => {
  try {
    const data = await clientApi.getClientList({
      page: 1,
      page_size: 10
    })
    console.log('客户列表:', data)
  } catch (error) {
    console.error('获取失败:', error.message)
  }
}
```

#### 方式二：按需导入

```javascript
import { login, getClientList, createBrand } from '@/api'

// 使用
await login({ username: 'admin', password: '123456' })
await getClientList({ page: 1, page_size: 10 })
await createBrand({ brand_name: '测试品牌', brand_description: '...', client_id: 1 })
```

## API 模块说明

### adminApi - 管理员相关

- `login(data)` - 管理员登录
- `logout()` - 管理员登出
- `register(data)` - 管理员注册

### clientApi - 客户管理

- `createClient(data)` - 创建客户
- `updateClient(id, data)` - 更新客户
- `deleteClient(id)` - 删除客户
- `getClientDetail(id)` - 获取客户详情
- `getClientList(params)` - 获取客户列表（分页）
- `searchClients(params)` - 搜索客户
- `enableClient(id)` - 启用客户
- `disableClient(id)` - 禁用客户

### brandApi - 品牌管理

- `createBrand(data)` - 创建品牌
- `updateBrand(id, data)` - 更新品牌
- `deleteBrand(id)` - 删除品牌
- `getBrandDetail(id)` - 获取品牌详情
- `getBrandList(params)` - 获取品牌列表（分页）
- `searchBrands(params)` - 搜索品牌

## Token 管理

Token 会自动从 localStorage 读取并添加到请求头。使用 `src/utils/auth.js` 中的工具函数管理 token：

```javascript
import { setToken, getToken, removeToken } from '@/utils/auth'

// 登录后保存 token
const response = await adminApi.login({ username, password })
setToken(response.token)

// 登出时清除 token
await adminApi.logout()
removeToken()
```

## 错误处理

所有 API 调用都会自动处理错误：

- **401 未授权**：自动清除 token 并跳转到登录页
- **400 请求错误**：返回错误信息
- **500 服务器错误**：返回错误信息
- **网络错误**：返回网络错误提示

在组件中可以这样处理：

```javascript
try {
  const data = await clientApi.getClientList()
  // 处理成功响应
} catch (error) {
  // error.status - HTTP 状态码
  // error.message - 错误消息
  // error.data - 错误详情
  console.error('请求失败:', error.message)
}
```

## 自定义请求

如果需要自定义请求，可以使用 `request` 实例：

```javascript
import { request } from '@/api'

const customRequest = async () => {
  return await request({
    url: '/api/v1/custom/endpoint',
    method: 'post',
    data: { ... }
  })
}
```
