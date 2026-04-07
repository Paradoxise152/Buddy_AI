/**
 * 权益管理相关 API
 */

import request from './request'

/**
 * 获取客户权益详情
 * @param {number} id - 权益ID（路径参数）
 * @returns {Promise<{id: number, benefit_name: string, benefit_quota: number, benefit_description: string, benefit_price: number, enabled: boolean, created_at: string, updated_at: string}>}
 */
export function getClientBenefitDetail(id) {
  return request({
    url: `/api/v1/admin/client-benefit/detail/${id}`,
    method: 'get'
  })
}

/**
 * 获取客户权益列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{list: Array, meta: Object}>} 返回包含权益列表和分页信息
 */
export function getClientBenefitList(params = {}) {
  return request({
    url: '/api/v1/admin/client-benefit/list',
    method: 'get',
    params
  })
}

/**
 * 为设备类型充值权益
 * @param {Object} data - 充值请求数据
 * @param {number} data.amount - 充值金额（单位：分）
 * @param {number} data.client_benefit_id - 权益ID（必填）
 * @param {number} data.device_model_id - 设备类型ID（必填）
 * @param {number} [data.duration_days] - 权益时长（天）
 * @param {string} [data.remark] - 备注
 * @param {string} [data.transaction_id] - 交易ID（冗余字段，可传空字符串）
 * @returns {Promise<Object>}
 */
export function rechargeDeviceModel(data) {
  return request({
    url: '/api/v1/admin/benefit/device-model/recharge',
    method: 'post',
    data
  })
}

/**
 * 创建客户权益
 * @param {Object} data - 创建请求数据
 * @param {string} data.benefit_name - 权益名称（必填）
 * @param {string} data.benefit_description - 权益描述（必填）
 * @param {number} data.benefit_price - 权益价格（必填）
 * @param {number} data.benefit_quota - 权益配额（必填）
 * @returns {Promise<Object>}
 */
export function createClientBenefit(data) {
  return request({
    url: '/api/v1/admin/client-benefit/create',
    method: 'post',
    data
  })
}

/**
 * 更新客户权益
 * @param {number} id - 权益ID（路径参数）
 * @param {Object} data - 更新请求数据
 * @param {string} [data.benefit_name] - 权益名称（可选）
 * @param {string} [data.benefit_description] - 权益描述（可选）
 * @param {number} [data.benefit_price] - 权益价格（可选）
 * @param {number} [data.benefit_quota] - 权益配额（可选）
 * @param {boolean} [data.enabled] - 是否启用（可选）
 * @returns {Promise<Object>}
 */
export function updateClientBenefit(id, data) {
  return request({
    url: `/api/v1/admin/client-benefit/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除客户权益
 * @param {number} id - 权益ID（路径参数）
 * @returns {Promise<Object>}
 */
export function deleteClientBenefit(id) {
  return request({
    url: `/api/v1/admin/client-benefit/delete/${id}`,
    method: 'delete'
  })
}

export default {
  getClientBenefitDetail,
  getClientBenefitList,
  rechargeDeviceModel,
  createClientBenefit,
  updateClientBenefit,
  deleteClientBenefit
}
