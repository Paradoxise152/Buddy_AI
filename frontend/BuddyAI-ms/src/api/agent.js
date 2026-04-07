import request from './request'

/**
 * 智能体管理相关 API
 */

/**
 * 创建智能体（客户端）
 * @param {Object} data - 创建智能体请求数据
 * @param {string} data.agent_name - 智能体名称（必填）
 * @param {string} [data.system_prompt] - 系统提示词
 * @param {string} [data.tts_voice_id] - TTS 音色ID
 * @param {string} [data.avatar_url] - 头像URL（相对路径）
 * @returns {Promise<{id: string, agent_name: string, system_prompt: string, tts_voice_id: string, avatar_url: string, created_at: string, updated_at: string}>}
 */
export function createAgent(data) {
  return request({
    url: '/manage/agent/create',
    method: 'post',
    data
  })
}

/**
 * 更新智能体信息（客户端）
 * @param {string} id - 智能体ID
 * @param {Object} data - 更新智能体请求数据
 * @param {string} [data.agent_name] - 智能体名称
 * @param {string} [data.system_prompt] - 系统提示词
 * @param {string} [data.tts_voice_id] - TTS 音色ID
 * @param {string} [data.avatar_url] - 头像URL（相对路径）
 * @returns {Promise<Object>}
 */
export function updateAgent(id, data) {
  return request({
    url: `/manage/agent/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除智能体（客户端）
 * @param {string} id - 智能体ID
 * @returns {Promise<Object>}
 */
export function deleteAgent(id) {
  return request({
    url: `/manage/agent/delete/${id}`,
    method: 'delete'
  })
}

/**
 * 获取智能体列表（客户端，支持搜索）
 * @param {Object} [params] - 查询参数
 * @param {string} [params.q] - 搜索关键词（智能体名称）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array<{id: string, agent_name: string, system_prompt: string, tts_voice_id: string, avatar_url: string, created_at: string, updated_at: string}>, meta: {page: number, page_size: number, total: number}}>}
 */
export function getAgentList(params = {}) {
  return request({
    url: '/manage/agent/list',
    method: 'get',
    params
  })
}

/**
 * 搜索智能体（按名称）- 已合并到getAgentList，保留此函数以兼容
 * @param {Object} params - 搜索参数
 * @param {string} params.q - 搜索关键词（智能体名称，必填）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array, meta: {page: number, page_size: number, total: number}}>}
 */
export function searchAgents(params) {
  return getAgentList(params)
}

export default {
  createAgent,
  updateAgent,
  deleteAgent,
  getAgentList,
  searchAgents
}
