/**
 * Token 管理工具
 * 提供 token 的存储和读取方法
 */

const TOKEN_KEY = 'asp_admin_token'
const USERNAME_KEY = 'asp_admin_username'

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
  localStorage.removeItem(USERNAME_KEY)
}

/**
 * 检查是否有 token
 * @returns {boolean}
 */
export function hasToken() {
  return !!getToken()
}

/**
 * 获取用户名
 * @returns {string|null} 用户名或 null
 */
export function getUsername() {
  return localStorage.getItem(USERNAME_KEY)
}

/**
 * 设置用户名
 * @param {string} username - 用户名
 */
export function setUsername(username) {
  localStorage.setItem(USERNAME_KEY, username)
}
