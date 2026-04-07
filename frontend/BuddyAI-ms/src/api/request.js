import axios from 'axios'
import { getToken, removeToken } from '@/utils/auth'
import router from '@/router'

// 创建 axios 实例
const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://192.168.110.68:8080/api/v1',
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
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
request.interceptors.response.use(
  (response) => {
    const res = response.data
    // 根据实际后端返回格式处理
    // 假设成功时返回 { code: 0, data: {...}, msg: '...' } 或直接返回数据
    if (res.code !== undefined && res.code !== 0 && res.code !== 200) {
      // 有错误码且不为 0 或 200
      const message = res.msg || res.message || '请求失败'
      
      // 401: Token 无效或过期
      if (res.code === 401) {
        removeToken()
        router.push('/vendor/login')
      }
      
      return Promise.reject(new Error(message))
    }
    // 返回实际业务数据
    return res.data !== undefined ? res.data : res
  },
  (error) => {
    // 统一处理错误响应
    if (error.response) {
      const { status, data } = error.response
      
      switch (status) {
        case 401:
          // Token 过期或未授权，清除 token 并跳转到登录页
          removeToken()
          if (window.location.pathname !== '/vendor/login') {
            router.push('/vendor/login')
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
      
      // 返回错误信息
      return Promise.reject({
        status,
        message: data?.msg || data?.message || data?.error || '请求失败',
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
