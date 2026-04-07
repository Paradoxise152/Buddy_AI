/**
 * 客户数据转换工具
 * 用于在 API 数据格式和 UI 数据格式之间转换
 */

/**
 * 将 API 返回的客户数据转换为 UI 显示格式
 * @param {Object} apiData - API 返回的客户数据
 * @param {number} apiData.id - 客户ID
 * @param {string} apiData.client_username - 客户用户名
 * @param {string} apiData.client_email - 客户邮箱
 * @param {number} apiData.device_count - 设备数量
 * @param {number} apiData.default_benefit_id - 默认权益ID
 * @param {number} apiData.benefit_duration_months - 权益时长（月）
 * @param {string} apiData.benefit_expire_at - 权益到期时间
 * @param {string} apiData.benefit_name - 产品名称（权益名称）
 * @param {number} apiData.benefit_quota - 对话次数（权益配额）
 * @param {number} apiData.status - 状态（0:禁用, 1:启用）
 * @param {number} [apiData.xiaozhi_user_id] - 小智用户ID
 * @param {number} [apiData.brand_count] - 品牌数量（如果 API 提供）
 * @param {number} [apiData.device_type_count] - 设备类型数量（如果 API 提供）
 * @param {string} [apiData.client_description] - 厂商描述
 * @returns {Object} UI 格式的客户数据
 */
export function apiToUI(apiData) {
  return {
    id: String(apiData.id),
    name: apiData.client_username || '',
    // 密码不在列表中显示，API 也不会返回
    password: '',
    productName: apiData.benefit_name || '-', // 产品名称（从 API 获取，保留用于向后兼容）
    deviceCount: apiData.device_count || 0,
    brandCount: apiData.brand_count || 0, // 品牌数量，初始化为0，后续通过展开时加载的数据计算
    deviceTypeCount: apiData.device_type_count || 0, // 设备类型数量，初始化为0，后续通过展开时加载的数据计算
    clientDescription: apiData.client_description || '', // 厂商描述
    permission: mapBenefitIdToPermission(apiData.default_benefit_id),
    membershipDuration: `${apiData.benefit_duration_months || 0}个月`,
    expirationDate: formatDate(apiData.benefit_expire_at),
    chatCount: apiData.benefit_quota || 0, // 对话次数（从 API 获取）
    status: mapStatusToText(apiData.status),
    showPassword: false,
    // 保留原始数据用于编辑
    _raw: apiData
  }
}

/**
 * 将 UI 表单数据转换为 API 请求格式（创建客户）
 * @param {Object} uiData - UI 表单数据
 * @returns {Object} API 请求格式
 */
export function uiToApiCreate(uiData) {
  const durationMonths = extractMonths(uiData.membershipDuration)
  
  return {
    client_username: uiData.name || '',
    client_email: uiData.email || `${uiData.name}@example.com`, // 如果没有邮箱，使用默认值
    plain_password: uiData.password || '',
    default_benefit_id: mapPermissionToBenefitId(uiData.permission),
    benefit_duration_months: durationMonths,
    // 注意：API 可能需要 benefit_expire_at，但创建时通常只需要 duration
    // 如果 API 需要，可以根据 startDate 和 duration 计算
  }
}

/**
 * 将 UI 表单数据转换为 API 请求格式（更新客户）
 * @param {Object} uiData - UI 表单数据
 * @returns {Object} API 请求格式
 */
export function uiToApiUpdate(uiData) {
  const updateData = {}
  
  if (uiData.name) {
    updateData.client_username = uiData.name
  }
  
  if (uiData.email) {
    updateData.client_email = uiData.email
  }
  
  if (uiData.password && uiData.password.trim() !== '') {
    updateData.new_password = uiData.password
  }
  
  if (uiData.permission) {
    updateData.default_benefit_id = mapPermissionToBenefitId(uiData.permission)
  }
  
  if (uiData.membershipDuration) {
    updateData.benefit_duration_months = extractMonths(uiData.membershipDuration)
  }
  
  return updateData
}

/**
 * 从会员时长字符串中提取月份数
 * @param {string} duration - 如 "12个月"
 * @returns {number} 月份数
 */
function extractMonths(duration) {
  if (!duration) return 0
  const match = duration.match(/(\d+)/)
  return match ? parseInt(match[1]) : 0
}

/**
 * 格式化日期
 * @param {string} dateStr - API 返回的日期字符串
 * @returns {string} YYYY-MM-DD 格式的日期
 */
function formatDate(dateStr) {
  if (!dateStr) return ''
  try {
    const date = new Date(dateStr)
    return date.toISOString().split('T')[0]
  } catch (e) {
    return ''
  }
}

/**
 * 将状态码映射为文本
 * @param {number} status - 状态码 (0: 禁用, 1: 启用)
 * @returns {string} '正常' 或 '禁用'
 */
function mapStatusToText(status) {
  // 假设 1 表示启用/正常，0 或其他值表示禁用
  return status === 1 ? '正常' : '禁用'
}

/**
 * 将权益ID映射为权限文本
 * @param {number} benefitId - 权益ID
 * @returns {string} 'VIP' 或 'SVIP'
 */
function mapBenefitIdToPermission(benefitId) {
  // 暂时使用简单的映射，可以根据实际业务逻辑调整
  // 假设 1 是 VIP，2 是 SVIP，或其他映射规则
  return benefitId === 2 ? 'SVIP' : 'VIP'
}

/**
 * 将权限文本映射为权益ID
 * @param {string} permission - 'VIP' 或 'SVIP'
 * @returns {number} 权益ID
 */
function mapPermissionToBenefitId(permission) {
  // 暂时使用简单的映射，可以根据实际业务逻辑调整
  return permission === 'SVIP' ? 2 : 1
}
