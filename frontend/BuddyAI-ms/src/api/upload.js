import request from './request'

/**
 * 文件上传相关 API
 */

/**
 * 上传文件到腾讯云 COS
 * @param {File} file - 要上传的文件
 * @param {string} bizType - 业务类型: agent_avatar, agent_emotion, user_audio, example_audio
 * @param {string} [refId] - 关联ID（可选）
 * @returns {Promise<{url: string, key: string}>}
 */
export function uploadFile(file, bizType, refId) {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('biz_type', bizType)
  if (refId) {
    formData.append('ref_id', refId)
  }

  return request({
    url: '/common/upload',
    method: 'post',
    data: formData,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
}

/**
 * 上传智能体头像
 * @param {File} file - 头像文件（限制: 2MB, jpg/png）
 * @param {string} [agentId] - 智能体ID（可选，作为 ref_id）
 * @returns {Promise<{url: string, key: string}>}
 */
export function uploadAgentAvatar(file, agentId) {
  return uploadFile(file, 'agent_avatar', agentId)
}

export default {
  uploadFile,
  uploadAgentAvatar
}
