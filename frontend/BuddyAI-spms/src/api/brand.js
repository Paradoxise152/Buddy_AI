import request from './request'

/**
 * 品牌管理相关 API
 */

/**
 * 创建品牌
 * @param {Object} data - 品牌创建请求数据
 * @param {string} data.brand_name - 品牌名称（必填）
 * @param {string} data.brand_description - 品牌描述（必填）
 * @param {number} data.client_id - 客户ID（必填）
 * @returns {Promise<{id: number, brand_name: string, brand_description: string, client_id: number, ...}>}
 */
export function createBrand(data) {
  return request({
    url: '/api/v1/admin/brand/create',
    method: 'post',
    data
  })
}

/**
 * 更新品牌信息
 * @param {number} id - 品牌ID
 * @param {Object} data - 品牌更新请求数据
 * @param {string} [data.brand_name] - 品牌名称（可选）
 * @param {string} [data.brand_description] - 品牌描述（可选）
 * @returns {Promise<Object>}
 */
export function updateBrand(id, data) {
  return request({
    url: `/api/v1/admin/brand/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除品牌（软删除）
 * @param {number} id - 品牌ID
 * @returns {Promise<Object>}
 */
export function deleteBrand(id) {
  return request({
    url: `/api/v1/admin/brand/delete/${id}`,
    method: 'delete'
  })
}

/**
 * 获取品牌详情
 * @param {number} id - 品牌ID
 * @returns {Promise<{id: number, brand_name: string, brand_description: string, client_id: number, ...}>}
 */
export function getBrandDetail(id) {
  return request({
    url: `/api/v1/admin/brand/detail/${id}`,
    method: 'get'
  })
}

/**
 * 获取品牌列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>} 返回包含品牌列表和分页信息
 */
export function getBrandList(params = {}) {
  return request({
    url: '/api/v1/admin/brand/list',
    method: 'get',
    params
  })
}

/**
 * 搜索品牌（按名称）
 * @param {Object} params - 搜索参数
 * @param {string} params.q - 搜索关键词（品牌名称，必填）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>} 返回包含品牌列表和分页信息
 */
export function searchBrands(params) {
  return request({
    url: '/api/v1/admin/brand/search',
    method: 'get',
    params
  })
}

/**
 * 根据客户ID获取品牌列表
 * @param {number} clientId - 客户ID（必填）
 * @param {Object} [params] - 其他查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{list: Array, meta: Object}>} 返回分页结果，包含品牌列表和分页信息
 * 品牌列表字段：id, brand_name, brand_description, device_type_count
 */
export function getBrandsByClientId(clientId, params = {}) {
  return request({
    url: '/api/v1/admin/brand/list-by-client',
    method: 'get',
    params: {
      client_id: clientId,
      ...params
    }
  })
}

export default {
  createBrand,
  updateBrand,
  deleteBrand,
  getBrandDetail,
  getBrandList,
  searchBrands,
  getBrandsByClientId
}
