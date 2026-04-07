/**
 * 智能体管理相关 API
 */

import request from './request'

/**
 * 获取审核列表
 * @param {Object} params - 查询参数
 * @param {number} [params.page] - 页码
 * @param {number} [params.page_size] - 每页数量
 * @param {number} [params.audit_status] - 审核状态 (1:待审核, 2:已通过, 3:已拒绝)
 * @param {string} [params.q] - 搜索关键词
 * @returns {Promise<{list: Array, meta: Object}>}
 */
export function getAuditList(params = {}) {
  return request({
    url: '/api/v1/admin/agent/audit/list',
    method: 'get',
    params
  })
}

/**
 * 审核通过
 * @param {string} id - 智能体ID
 * @returns {Promise<Object>}
 */
export function approveAgent(id) {
  return request({
    url: `/api/v1/admin/agent/audit/${id}/approve`,
    method: 'post'
  })
}

/**
 * 审核拒绝
 * @param {string} id - 智能体ID
 * @returns {Promise<Object>}
 */
export function rejectAgent(id) {
  return request({
    url: `/api/v1/admin/agent/audit/${id}/reject`,
    method: 'post'
  })
}

/**
 * 获取智能体详情
 * @param {string} id - 智能体ID
 * @returns {Promise<AgentDetail>}
 */
export function getAgentDetail(id) {
  return request({
    url: `/api/v1/admin/agent/detail/${id}`,
    method: 'get'
  })
}

/**
 * 根据客户ID获取智能体列表
 * @param {number} clientId - 客户ID（路径参数）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{list: Array, meta: Object}>}
 */
export function getAgentsByClientId(clientId, params = {}) {
  return request({
    url: `/api/v1/admin/agent/list/client/${clientId}`,
    method: 'get',
    params
  })
}

export default {
  getAuditList,
  approveAgent,
  rejectAgent,
  getAgentDetail,
  getAgentsByClientId
}
