/**
 * 头像 URL 处理工具函数
 */

const COS_BASE_URL = 'https://cn-buddy-ai-1325519451.cos.ap-shanghai.myqcloud.com/'

/**
 * 获取完整的头像 URL
 * @param {string} avatarUrl - 头像相对路径（key）或完整 URL
 * @returns {string|null} 完整的头像 URL，如果 avatarUrl 为空则返回 null
 */
export function getAvatarUrl(avatarUrl) {
  if (!avatarUrl) {
    return null
  }
  
  // 如果已经是完整 URL，直接返回
  if (avatarUrl.startsWith('http://') || avatarUrl.startsWith('https://')) {
    return avatarUrl
  }
  
  // 拼接 COS 基础 URL
  return COS_BASE_URL + avatarUrl
}

export default {
  getAvatarUrl
}
