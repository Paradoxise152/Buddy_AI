import request from './request'

/**
 * 管理员相关 API
 */

/**
 * 管理员登录
 * @param {Object} data - 登录请求数据
 * @param {string} data.username - 用户名
 * @param {string} data.password - 密码
 * @returns {Promise<{token: string, user: {id: number, username: string, email: string}}>}
 */
export function login(data) {
  return request({
    url: '/api/v1/admin/login',
    method: 'post',
    data
  })
}

/**
 * 管理员登出
 * @returns {Promise<{msg: string}>}
 */
export function logout() {
  return request({
    url: '/api/v1/admin/logout',
    method: 'post'
  })
}

/**
 * 管理员注册
 * @param {Object} data - 注册请求数据
 * @param {string} data.username - 用户名（必填）
 * @param {string} data.password - 密码（必填，最少6位）
 * @param {string} [data.email] - 邮箱（可选）
 * @returns {Promise<Object>}
 */
export function register(data) {
  return request({
    url: '/api/v1/admin/register',
    method: 'post',
    data
  })
}

/**
 * 管理员修改密码
 * @param {Object} data - 修改密码请求数据
 * @param {string} data.old_password - 旧密码（必填）
 * @param {string} data.new_password - 新密码（必填）
 * @returns {Promise<Object>}
 */
export function updatePassword(data) {
  return request({
    url: '/api/v1/admin/profile/password',
    method: 'put',
    data
  })
}

export default {
  login,
  logout,
  register,
  updatePassword
}
