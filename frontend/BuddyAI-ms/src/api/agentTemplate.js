import request from './request'

/**
 * 智能体模板相关 API
 */

/**
 * 获取智能体模板列表（支持搜索和分页）
 * @param {Object} [params] - 查询参数
 * @param {string} [params.q] - 搜索关键词
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array<{id: string, agent_name: string, agent_code: string, system_prompt: string, ...}>, meta: {page: number, page_size: number, total: number}}>}
 */
export function getAgentTemplateList(params = {}) {
  return request({
    url: '/manage/agent-template/list',
    method: 'get',
    params
  })
}

/**
 * 获取智能体模板详情
 * @param {string} id - 模板ID
 * @returns {Promise<{id: string, agent_name: string, agent_code: string, system_prompt: string, ...}>}
 */
export function getAgentTemplateDetail(id) {
  return request({
    url: `/manage/agent-template/detail/${id}`,
    method: 'get'
  })
}

export default {
  getAgentTemplateList,
  getAgentTemplateDetail
}
