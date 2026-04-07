import request from './request'

/**
 * 音色管理相关 API
 */

/**
 * 创建音色
 * @param {Object} data - 创建音色请求数据
 * @param {string} data.name - 音色名称（必填）
 * @param {string} data.tts_model_id - TTS 模型ID（必填）
 * @param {string} data.tts_voice - TTS 音色标识（必填）
 * @param {string} [data.languages] - 支持语言
 * @param {string} [data.reference_audio] - 参考音频URL
 * @param {string} [data.reference_text] - 参考文本
 * @param {string} [data.remark] - 备注
 * @param {number} [data.sort] - 排序
 * @param {string} [data.voice_demo] - 音色演示URL
 * @returns {Promise<{id: string, name: string, tts_model_id: string, tts_voice: string, ...}>}
 */
export function createVoice(data) {
  return request({
    url: '/manage/voice/create',
    method: 'post',
    data
  })
}

/**
 * 更新音色信息
 * @param {string} id - 音色ID
 * @param {Object} data - 更新音色请求数据
 * @param {string} [data.name] - 音色名称
 * @param {string} [data.tts_model_id] - TTS 模型ID
 * @param {string} [data.tts_voice] - TTS 音色标识
 * @param {string} [data.languages] - 支持语言
 * @param {string} [data.reference_audio] - 参考音频URL
 * @param {string} [data.reference_text] - 参考文本
 * @param {string} [data.remark] - 备注
 * @param {number} [data.sort] - 排序
 * @param {string} [data.voice_demo] - 音色演示URL
 * @returns {Promise<Object>}
 */
export function updateVoice(id, data) {
  return request({
    url: `/manage/voice/update/${id}`,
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
    url: `/manage/voice/delete/${id}`,
    method: 'delete'
  })
}

/**
 * 获取音色详情
 * @param {string} id - 音色ID
 * @returns {Promise<{id: string, name: string, tts_model_id: string, tts_voice: string, ...}>}
 */
export function getVoiceDetail(id) {
  return request({
    url: `/manage/voice/detail/${id}`,
    method: 'get'
  })
}

/**
 * 获取音色列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {string} [params.tts_model_id] - TTS 模型ID
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @returns {Promise<{data: Array, total: number, page: number, page_size: number}>}
 */
export function getVoiceList(params = {}) {
  return request({
    url: '/manage/voice/list',
    method: 'get',
    params
  })
}

/**
 * 获取客户端语音模型列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码（从1开始）
 * @param {number} [params.page_size] - 每页数量（1-100）
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @returns {Promise<{list: Array<{id: string, name: string, tts_model_id: string, tts_model_name: string, tts_voice: string, ...}>, meta: {page: number, page_size: number, total: number}}>}
 */
export function getClientVoiceList(params = {}) {
  return request({
    url: '/manage/client/voice/list',
    method: 'get',
    params
  })
}

export default {
  createVoice,
  updateVoice,
  deleteVoice,
  getVoiceDetail,
  getVoiceList,
  getClientVoiceList
}
