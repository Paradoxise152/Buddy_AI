/**
 * API 模块统一导出
 */

import * as clientApi from './client'
import * as voiceApi from './voice'
import * as agentApi from './agent'
import * as brandApi from './brand'
import * as deviceTypeApi from './deviceType'
import * as deviceApi from './device'
import * as agentTemplateApi from './agentTemplate'
import * as uploadApi from './upload'
import * as llmApi from './llm'

// 导出所有 API 模块
export { clientApi, voiceApi, agentApi, brandApi, deviceTypeApi, deviceApi, agentTemplateApi, uploadApi, llmApi }

// 也可以按需导出常用方法
export {
  // Client API
  clientLogin,
  clientLogout,
  updatePassword,
  getClientProfile,
  updateProfile
} from './client'

export {
  // Voice API
  createVoice,
  updateVoice,
  deleteVoice,
  getVoiceDetail,
  getVoiceList,
  getClientVoiceList
} from './voice'

export {
  // Agent API
  createAgent,
  updateAgent,
  deleteAgent,
  getAgentList,
  searchAgents
} from './agent'

export {
  // Brand API
  getClientBrandList,
  searchBrands,
  getBrandDetail,
  createBrand,
  updateBrand,
  deleteBrand
} from './brand'

export {
  // Device Type API
  getDeviceTypeList,
  searchDeviceModels,
  getDeviceModelDetail,
  createDeviceType,
  updateDeviceType,
  deleteDeviceType
} from './deviceType'
