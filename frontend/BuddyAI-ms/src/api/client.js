import request from './request'

/**
 * 客户相关 API
 */

/**
 * 客户登录
 * @param {Object} data - 登录请求数据
 * @param {string} data.username - 用户名（必填）
 * @param {string} data.password - 密码（必填）
 * @returns {Promise<{token: string, user: {id: number, client_username: string, client_email: string, status: number}}>}
 */
export function clientLogin(data) {
  return request({
    url: '/manage/client/login',
    method: 'post',
    data
  })
}

/**
 * 客户登出
 * @returns {Promise<{msg: string}>}
 */
export function clientLogout() {
  return request({
    url: '/manage/client/logout',
    method: 'post'
  })
}

/**
 * 更新客户密码
 * @param {Object} data - 更新密码请求数据
 * @param {string} data.old_password - 旧密码（必填）
 * @param {string} data.new_password - 新密码（必填，最少6位）
 * @returns {Promise<Object>}
 */
export function updatePassword(data) {
  return request({
    url: '/manage/client/password',
    method: 'put',
    data
  })
}

/**
 * 获取客户个人信息
 * @returns {Promise<Object>} 客户个人信息，包含用户名、邮箱等信息
 */
export function getClientProfile() {
  return request({
    url: '/manage/client/profile',
    method: 'get'
  })
}

/**
 * 更新客户个人信息
 * @param {Object} data - 更新个人信息请求数据
 * @param {string} data.username - 用户名（必填）
 * @param {string} data.email - 邮箱（必填）
 * @returns {Promise<Object>}
 */
export function updateProfile(data) {
  return request({
    url: '/manage/client/profile',
    method: 'put',
    data
  })
}

export default {
  clientLogin,
  clientLogout,
  updatePassword,
  getClientProfile,
  updateProfile
}
