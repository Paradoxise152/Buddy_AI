import request from './request'

/**
 * 品牌管理相关 API（客户端）
 */

/**
 * 获取客户品牌列表（支持分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array<{id: number, brand_name: string, brand_description: string, device_type_count: number, device_count: number, created_at: string}>, meta: {page: number, page_size: number, total: number}}>}
 */
export function getClientBrandList(params = {}) {
  return request({
    url: '/manage/client/brand',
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
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array, meta: {page: number, page_size: number, total: number}}>}
 */
export function searchBrands(params) {
  return request({
    url: '/manage/client/brand/search',
    method: 'get',
    params
  })
}

/**
 * 获取品牌详情
 * @param {number} id - 品牌ID
 * @returns {Promise<{id: number, brand_name: string, brand_description: string, created_at: string, device_count: number, device_type_count: number}>}
 */
export function getBrandDetail(id) {
  return request({
    url: `/manage/client/brand/${id}`,
    method: 'get'
  })
}

/**
 * 创建品牌
 * @param {Object} data - 创建品牌请求数据
 * @param {string} data.brand_name - 品牌名称（必填）
 * @param {string} [data.brand_description] - 品牌描述
 * @returns {Promise<{id: number, brand_name: string, brand_description: string}>}
 */
export function createBrand(data) {
  return request({
    url: '/manage/client/brand',
    method: 'post',
    data
  })
}

/**
 * 更新品牌信息
 * @param {number} id - 品牌ID
 * @param {Object} data - 更新品牌请求数据
 * @param {string} [data.brand_name] - 品牌名称
 * @param {string} [data.brand_description] - 品牌描述
 * @returns {Promise<Object>}
 */
export function updateBrand(id, data) {
  return request({
    url: `/manage/client/brand/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除品牌
 * @param {number} id - 品牌ID
 * @returns {Promise<Object>}
 */
export function deleteBrand(id) {
  return request({
    url: `/manage/client/brand/${id}`,
    method: 'delete'
  })
}

export default {
  getClientBrandList,
  searchBrands,
  getBrandDetail,
  createBrand,
  updateBrand,
  deleteBrand
}
