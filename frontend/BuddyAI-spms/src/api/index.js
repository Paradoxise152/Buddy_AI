/**
 * API 统一导出入口
 * 方便在组件中统一导入使用
 */

import request from './request'
import * as adminApi from './admin'
import * as clientApi from './client'
import * as brandApi from './brand'
import * as voiceApi from './voice'
import * as deviceTypeApi from './deviceType'
import * as benefitApi from './benefit'
import * as agentApi from './agent'
import * as commonApi from './common'
import * as deviceApi from './device'

// 导出所有 API 模块
export { adminApi, clientApi, brandApi, voiceApi, deviceTypeApi, benefitApi, agentApi, commonApi, deviceApi }

// 导出 request 实例（用于自定义请求）
export { default as request } from './request'

// 也可以按需导出单个方法
export {
  login,
  logout,
  register,
  updatePassword
} from './admin'

export {
  createClient,
  updateClient,
  deleteClient,
  getClientDetail,
  getClientList,
  searchClients,
  enableClient,
  disableClient
} from './client'

export {
  createBrand,
  updateBrand,
  deleteBrand,
  getBrandDetail,
  getBrandList,
  searchBrands,
  getBrandsByClientId
} from './brand'

export {
  getDeviceTypesByBrandId,
  createDeviceModel
} from './deviceType'

export {
  getClientBenefitDetail,
  getClientBenefitList,
  rechargeDeviceModel,
  createClientBenefit,
  updateClientBenefit,
  deleteClientBenefit
} from './benefit'

export {
  createVoice,
  updateVoice,
  deleteVoice,
  getVoiceDetail,
  getVoiceList,
  enableVoice,
  disableVoice
} from './voice'

export {
  getAuditList,
  approveAgent,
  rejectAgent,
  getAgentDetail,
  getAgentsByClientId
} from './agent'

export {
  getDeviceList,
  getDeviceByMac,
  getDeviceBySn,
  enableDevice,
  disableDevice,
  activateDevice,
  importDevices
} from './device'
