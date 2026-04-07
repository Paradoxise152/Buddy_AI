import request from './request'

/**
 * 客户管理相关 API
 */

/**
 * 创建客户
 * @param {Object} data - 客户创建请求数据
 * @param {string} data.client_username - 客户用户名（必填）
 * @param {string} data.client_email - 客户邮箱（必填）
 * @param {string} data.plain_password - 密码（必填，最少6位）
 * @param {number} data.default_benefit_id - 默认权益ID（必填）
 * @param {number} [data.benefit_duration_months] - 权益时长（月，可选，最小值0）
 * @param {number} [data.xiaozhi_user_id] - 小智用户ID（可选，最小值1）
 * @returns {Promise<{id: number, client_username: string, client_email: string, benefit_name: string, benefit_quota: number, ...}>}
 */
export function createClient(data) {
  return request({
    url: '/api/v1/admin/client/create',
    method: 'post',
    data
  })
}

/**
 * 更新客户信息
 * @param {number} id - 客户ID
 * @param {Object} data - 客户更新请求数据
 * @param {string} [data.client_username] - 客户用户名（可选）
 * @param {string} [data.client_email] - 客户邮箱（可选）
 * @param {string} [data.new_password] - 新密码（可选，最少6位）
 * @param {number} [data.default_benefit_id] - 默认权益ID（可选）
 * @param {number} [data.benefit_duration_months] - 权益时长（月，可选，最小值0）
 * @returns {Promise<Object>}
 */
export function updateClient(id, data) {
  return request({
    url: `/api/v1/admin/client/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除客户（软删除）
 * @param {number} id - 客户ID
 * @returns {Promise<Object>}
 */
export function deleteClient(id) {
  return request({
    url: `/api/v1/admin/client/delete/${id}`,
    method: 'delete'
  })
}

/**
 * 获取客户详情
 * @param {number} id - 客户ID
 * @returns {Promise<{id: number, client_username: string, client_email: string, status: number, benefit_name: string, benefit_quota: number, ...}>}
 */
export function getClientDetail(id) {
  return request({
    url: `/api/v1/admin/client/detail/${id}`,
    method: 'get'
  })
}

/**
 * 获取客户列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>} 返回包含客户列表和分页信息
 */
export function getClientList(params = {}) {
  return request({
    url: '/api/v1/admin/client/list',
    method: 'get',
    params
  })
}

/**
 * 搜索客户（按名称）
 * @param {Object} params - 搜索参数
 * @param {string} params.q - 搜索关键词（客户名称，必填）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>} 返回包含客户列表和分页信息
 */
export function searchClients(params) {
  return request({
    url: '/api/v1/admin/client/search',
    method: 'get',
    params
  })
}

/**
 * 启用客户
 * @param {number} id - 客户ID
 * @returns {Promise<Object>}
 */
export function enableClient(id) {
  return request({
    url: `/api/v1/admin/client/enable/${id}`,
    method: 'post'
  })
}

/**
 * 禁用客户
 * @param {number} id - 客户ID
 * @returns {Promise<Object>}
 */
export function disableClient(id) {
  return request({
    url: `/api/v1/admin/client/disable/${id}`,
    method: 'post'
  })
}

export default {
  createClient,
  updateClient,
  deleteClient,
  getClientDetail,
  getClientList,
  searchClients,
  enableClient,
  disableClient
}
