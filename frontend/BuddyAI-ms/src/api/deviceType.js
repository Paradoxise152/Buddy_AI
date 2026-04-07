import request from './request'

/**
 * 设备类型管理相关 API（客户端）
 */

/**
 * 获取品牌下的设备类型列表（按品牌列出）
 * @param {number} brandId - 品牌ID
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array<{id: number, name: string, board?: string, brand_id: number, brand_name: string, client_benefit_id: number, default_agent_id: string, status: boolean, created_at: string, updated_at: string}>, meta: {page: number, page_size: number, total: number}}>}
 */
export function getDeviceTypeList(brandId, params = {}) {
  return request({
    url: `/manage/client/device-model/brand/${brandId}`,
    method: 'get',
    params
  })
}

/**
 * 搜索设备类型（搜索客户旗下所有品牌的设备类型）
 * @param {Object} params - 搜索参数
 * @param {string} [params.q] - 搜索关键词（设备类型名称）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array, meta: {page: number, page_size: number, total: number}}>}
 */
export function searchDeviceModels(params = {}) {
  return request({
    url: '/manage/client/device-model/list',
    method: 'get',
    params
  })
}

/**
 * 获取设备类型详情
 * @param {number} id - 设备类型ID
 * @returns {Promise<{id: number, name: string, board?: string, brand_id: number, brand_name: string, client_benefit_id: number, default_agent_id: string, status: boolean, created_at: string, updated_at: string}>}
 */
export function getDeviceModelDetail(id) {
  return request({
    url: `/manage/client/device-model/detail/${id}`,
    method: 'get'
  })
}

/**
 * 创建设备类型
 * @param {Object} data - 创建设备类型请求数据
 * @param {number} data.brand_id - 品牌ID（必填）
 * @param {number} data.client_benefit_id - 客户权益ID（必填）
 * @param {string} data.default_agent_id - 默认智能体ID（必填，最大32字符）
 * @param {string} data.name - 设备类型名称（必填，最大100字符）
 * @param {string} [data.board] - 板型（可选，最大50字符）
 * @returns {Promise<Object>}
 */
export function createDeviceType(data) {
  return request({
    url: '/manage/client/device-model/create',
    method: 'post',
    data
  })
}

/**
 * 更新设备类型信息
 * @param {number} id - 设备类型ID
 * @param {Object} data - 更新设备类型请求数据
 * @param {string} [data.name] - 设备类型名称（最大100字符）
 * @param {string} [data.board] - 板型（最大50字符）
 * @param {number} [data.client_benefit_id] - 客户权益ID
 * @param {string} [data.default_agent_id] - 默认智能体ID（最大32字符）
 * @param {boolean} [data.status] - 状态
 * @returns {Promise<Object>}
 */
export function updateDeviceType(id, data) {
  return request({
    url: `/manage/client/device-model/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除设备类型
 * @param {number} id - 设备类型ID
 * @returns {Promise<Object>}
 */
export function deleteDeviceType(id) {
  return request({
    url: `/manage/client/device-model/delete/${id}`,
    method: 'delete'
  })
}

export default {
  getDeviceTypeList,
  searchDeviceModels,
  getDeviceModelDetail,
  createDeviceType,
  updateDeviceType,
  deleteDeviceType
}
