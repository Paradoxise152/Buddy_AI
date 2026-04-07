import request from './request'

/**
 * 设备管理相关 API（客户端）
 */

/**
 * 获取客户设备列表（支持分页和筛选）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码
 * @param {number} [params.page_size] - 每页数量
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否倒序
 * @param {number} [params.device_model_id] - 设备型号ID（筛选）
 * @returns {Promise<{list: Array, meta: {page: number, page_size: number, total: number}}>}
 */
export function getClientDeviceList(params = {}) {
  return request({
    url: '/manage/client/device/list',
    method: 'get',
    params
  })
}

export default {
  getClientDeviceList
}
