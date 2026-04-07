/**
 * Token 管理工具
 * 提供 token 的存储和读取方法
 */

const TOKEN_KEY = 'client_token'

/**
 * 获取 token
 * @returns {string|null} token 字符串或 null
 */
export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

/**
 * 设置 token
 * @param {string} token - JWT token
 */
export function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token)
}

/**
 * 移除 token
 */
export function removeToken() {
  localStorage.removeItem(TOKEN_KEY)
}

/**
 * 检查是否有 token
 * @returns {boolean}
 */
export function hasToken() {
  return !!getToken()
}
