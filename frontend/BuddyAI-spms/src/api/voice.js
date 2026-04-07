import request from './request'

/**
 * 音色管理相关 API
 */

/**
 * 创建音色
 * @param {Object} data - 音色创建请求数据
 * @param {string} data.name - 音色名称（必填）
 * @param {string} data.tts_model_id - TTS 模型ID（必填）
 * @param {string} data.tts_voice - TTS 音色标识（必填）
 * @param {string} [data.remark] - 音色描述（可选）
 * @param {string} [data.languages] - 语言（可选）
 * @param {string} [data.reference_audio] - 参考音频（可选）
 * @param {string} [data.reference_text] - 参考文本（可选）
 * @param {string} [data.voice_demo] - 音色演示（可选）
 * @param {number} [data.sort] - 排序（可选）
 * @returns {Promise<{id: string, name: string, remark: string, ...}>}
 */
export function createVoice(data) {
  return request({
    url: '/api/v1/manage/voice/create',
    method: 'post',
    data
  })
}

/**
 * 更新音色信息
 * @param {string} id - 音色ID
 * @param {Object} data - 音色更新请求数据
 * @param {string} [data.name] - 音色名称（可选）
 * @param {string} [data.tts_model_id] - TTS 模型ID（可选）
 * @param {string} [data.tts_voice] - TTS 音色标识（可选）
 * @param {string} [data.remark] - 音色描述（可选）
 * @param {string} [data.languages] - 语言（可选）
 * @param {string} [data.reference_audio] - 参考音频（可选）
 * @param {string} [data.reference_text] - 参考文本（可选）
 * @param {string} [data.voice_demo] - 音色演示（可选）
 * @param {number} [data.sort] - 排序（可选）
 * @returns {Promise<Object>}
 */
export function updateVoice(id, data) {
  return request({
    url: `/api/v1/manage/voice/update/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除音色
 * @param {string} id - 音色ID
 * @returns {Promise<Object>}
 */
export function deleteVoice(id) {
  return request({
    url: `/api/v1/manage/voice/delete/${id}`,
    method: 'delete'
  })
}

/**
 * 获取音色详情
 * @param {string} id - 音色ID
 * @returns {Promise<{id: string, name: string, remark: string, tts_model_name: string, ...}>}
 */
export function getVoiceDetail(id) {
  return request({
    url: `/api/v1/manage/voice/detail/${id}`,
    method: 'get'
  })
}

/**
 * 获取音色列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {string} [params.tts_model_id] - TTS 模型ID（可选）
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>} 返回包含音色列表和分页信息
 */
export function getVoiceList(params = {}) {
  return request({
    url: '/api/v1/manage/voice/list',
    method: 'get',
    params
  })
}

/**
 * 启用音色
 * @param {string} id - 音色ID
 * @returns {Promise<Object>}
 */
export function enableVoice(id) {
  return request({
    url: `/api/v1/manage/voice/enable/${id}`,
    method: 'post'
  })
}

/**
 * 禁用音色
 * @param {string} id - 音色ID
 * @returns {Promise<Object>}
 */
export function disableVoice(id) {
  return request({
    url: `/api/v1/manage/voice/disable/${id}`,
    method: 'post'
  })
}

export default {
  createVoice,
  updateVoice,
  deleteVoice,
  getVoiceDetail,
  getVoiceList,
  enableVoice,
  disableVoice
}
