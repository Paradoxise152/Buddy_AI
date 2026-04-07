import request from './request'

/**
 * 设备类型管理相关 API
 */

/**
 * 根据品牌ID获取设备类型列表
 * @param {number} brandId - 品牌ID（必填）
 * @param {Object} [params] - 其他查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.q] - 搜索关键词
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array, meta: Object}>} 返回分页结果，包含设备类型列表和分页信息
 * 设备类型列表字段：id, name, client_benefit_id, brand_id, status
 * 注意：API 返回的字段是 `name` 而不是 `device_type_name`，需要在数据转换时处理
 */
export function getDeviceTypesByBrandId(brandId, params = {}) {
  return request({
    url: '/api/v1/admin/device-model/list-by-brand',
    method: 'get',
    params: {
      brand_id: brandId,
      ...params
    }
  })
}

/**
 * 创建设备类型
 * @param {Object} data - 设备类型创建请求数据
 * @param {number} data.brand_id - 品牌ID（必填）
 * @param {string} data.name - 设备类型名称（必填）
 * @param {string} data.default_agent_id - 智能体ID（必填）
 * @param {number} data.client_benefit_id - 权益ID（必填）
 * @param {number} data.duration - 权益时长（天）（必填）
 * @param {string} [data.board] - 开发板型号（可选）
 * @returns {Promise<Object>}
 */
export function createDeviceModel(data) {
  return request({
    url: '/api/v1/admin/device-model/create',
    method: 'post',
    data
  })
}

export default {
  getDeviceTypesByBrandId,
  createDeviceModel
}
