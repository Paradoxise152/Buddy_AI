/**
 * 设备管理相关 API
 */

import request from './request'

/**
 * 获取设备列表（分页）
 * @param {Object} [params] - 查询参数
 * @param {number} [params.page] - 页码
 * @param {number} [params.page_size] - 每页数量
 * @param {string} [params.sort] - 排序字段
 * @param {boolean} [params.desc] - 是否降序
 * @param {number} [params.device_model_id] - 设备类型ID
 * @returns {Promise<{list: Array, meta: Object}>} 返回包含设备列表和分页信息
 */
export function getDeviceList(params = {}) {
  return request({
    url: '/api/v1/admin/device/list',
    method: 'get',
    params
  })
}

/**
 * 按MAC地址查询设备
 * @param {string} mac - MAC地址
 * @returns {Promise<Object>} 返回设备信息
 */
export function getDeviceByMac(mac) {
  return request({
    url: `/api/v1/admin/device/mac/${mac}`,
    method: 'get'
  })
}

/**
 * 按序列号查询设备
 * @param {string} sn - 序列号
 * @returns {Promise<Object>} 返回设备信息
 */
export function getDeviceBySn(sn) {
  return request({
    url: `/api/v1/admin/device/sn/${sn}`,
    method: 'get'
  })
}

/**
 * 启用设备
 * @param {string} id - 设备ID
 * @returns {Promise<Object>}
 */
export function enableDevice(id) {
  return request({
    url: `/api/v1/admin/device/enable/${id}`,
    method: 'put'
  })
}

/**
 * 禁用设备
 * @param {string} id - 设备ID
 * @returns {Promise<Object>}
 */
export function disableDevice(id) {
  return request({
    url: `/api/v1/admin/device/disable/${id}`,
    method: 'put'
  })
}

/**
 * 激活设备
 * @param {string} id - 设备ID
 * @returns {Promise<Object>}
 */
export function activateDevice(id) {
  return request({
    url: `/api/v1/admin/device/activate/${id}`,
    method: 'put'
  })
}

/**
 * 批量导入设备
 * @param {Array<Object>} devices - 设备数据数组
 * @param {string} devices[].board - 主板型号
 * @param {number} devices[].device_model_id - 设备类型ID
 * @param {string} devices[].mac_address - MAC地址
 * @param {string} devices[].name - 设备名称
 * @param {string} devices[].sn - 序列号
 * @param {boolean} [devices[].is_activated] - 是否激活（默认false）
 * @returns {Promise<Object>} 返回导入结果 {msg, success_count, failed_count, success_ids, failed}
 */
export function importDevices(devices) {
  return request({
    url: '/api/v1/admin/device/import',
    method: 'post',
    data: devices
  })
}

export default {
  getDeviceList,
  getDeviceByMac,
  getDeviceBySn,
  enableDevice,
  disableDevice,
  activateDevice,
  importDevices
}
