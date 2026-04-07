import axios from 'axios'
import { getToken, removeToken } from '../utils/auth'

// 创建 axios 实例
const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://192.168.110.68:8080',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    // 自动添加 JWT token 到请求头
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    
    // 确保数字字段保持为数字类型（避免被序列化为字符串）
    if (config.data && typeof config.data === 'object') {
      const numericFields = ['client_id', 'brand_id', 'device_model_id', 'default_agent_id', 'client_benefit_id', 'amount', 'duration_days', 'duration']
      const transformData = (obj) => {
        if (Array.isArray(obj)) {
          return obj.map(transformData)
        } else if (obj !== null && typeof obj === 'object') {
          const result = {}
          for (const key in obj) {
            if (numericFields.includes(key) && obj[key] !== null && obj[key] !== undefined) {
              // 确保数字字段是数字类型
              const numValue = Number(obj[key])
              result[key] = isNaN(numValue) ? obj[key] : numValue
            } else {
              result[key] = transformData(obj[key])
            }
          }
          return result
        }
        return obj
      }
      config.data = transformData(config.data)
    }
    
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response) => {
    // 直接返回响应数据
    return response.data
  },
  (error) => {
    // 统一处理错误响应
    if (error.response) {
      const { status, data } = error.response
      
      switch (status) {
        case 401:
          // Token 过期或未授权，清除 token 并跳转到登录页
          removeToken()
          // 使用 window.location 跳转，避免循环依赖
          if (window.location.pathname !== '/login') {
            window.location.href = '/login'
          }
          break
        case 400:
          // 请求参数错误
          console.error('请求参数错误:', data)
          break
        case 500:
          // 服务器错误
          console.error('服务器错误:', data)
          break
        default:
          console.error('请求错误:', data)
      }
      
      // 返回错误信息，让调用方可以处理
      return Promise.reject({
        status,
        message: data?.message || data?.error || '请求失败',
        data
      })
    } else if (error.request) {
      // 请求已发出但没有收到响应
      console.error('网络错误:', error.message)
      return Promise.reject({
        status: 0,
        message: '网络错误，请检查网络连接',
        error
      })
    } else {
      // 其他错误
      console.error('请求配置错误:', error.message)
      return Promise.reject({
        status: -1,
        message: error.message || '请求失败',
        error
      })
    }
  }
)

export default request
