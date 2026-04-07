<template>
  <div class="dashboard-container">
    <header class="dashboard-header">
      <div class="header-left">
        <h1 class="dashboard-title">厂商管理后台</h1>
        <span class="vendor-id">{{ vendorId }}</span>
      </div>
      <UserAccount />
    </header>

    <main class="dashboard-main">
      <div class="toolbar">
        <div class="toolbar-right">
          <button @click="handleGoToAgents" class="btn btn-primary">
            智能体管理
        </button>
        </div>
      </div>

      <div v-if="loading" class="loading-state">
        加载中...
      </div>

      <div v-else-if="brands.length === 0" class="empty-state">
        暂无品牌数据
      </div>

      <div v-else class="brand-list">
        <div
          v-for="brand in brands"
          :key="brand.id"
          class="brand-item"
        >
          <div class="brand-header" @click="toggleBrand(brand.id)">
            <svg
              :class="['chevron-icon', { expanded: expandedBrands.includes(brand.id) }]"
              viewBox="0 0 24 24"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path d="M9 18l6-6-6-6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
            <span class="brand-name">{{ brand.brand_name }}</span>
            <img
              v-if="brand.icon_url"
              :src="getAvatarUrl(brand.icon_url)"
              :alt="brand.brand_name + ' 图标'"
              class="brand-icon"
              @error="handleIconError"
              @click.stop="handleIconClick(brand.icon_url)"
            />
            <span class="device-count">{{ brand.device_type_count || 0 }}个设备类型</span>
            <div class="brand-actions" @click.stop>
              <button
                @click="handleAddDeviceType(brand)"
                class="action-btn add-device-btn"
                title="添加设备类型"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                </svg>
                <span>添加设备类型</span>
              </button>
              <button
                @click="handleEditBrand(brand)"
                class="action-btn edit-btn"
                title="编辑"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04c.39-.39.39-1.02 0-1.41l-2.34-2.34c-.39-.39-1.02-.39-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z" fill="currentColor"/>
                </svg>
              </button>
              <button
                @click="handleDeleteBrand(brand.id)"
                class="action-btn delete-btn"
                title="删除"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z" fill="currentColor"/>
                </svg>
              </button>
            </div>
          </div>

          <!-- 设备类型列表（展开时显示） -->
          <div v-if="expandedBrands.includes(brand.id)" class="device-types-container">
            <div v-if="loadingDeviceTypes[brand.id]" class="loading-device-types">
              加载中...
            </div>
            <div v-else-if="!deviceTypes[brand.id] || deviceTypes[brand.id].length === 0" class="empty-device-types">
              暂无设备类型
            </div>
            <div v-else class="device-types-table">
              <table class="device-type-table">
                <thead>
                  <tr>
                    <th>名称</th>
                    <th>开发板</th>
                    <th>智能体</th>
                    <th>到期时间</th>
                    <th>状态</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="deviceType in deviceTypes[brand.id]" :key="deviceType.id">
                    <td class="device-type-name-cell">{{ deviceType.name }}</td>
                    <td class="device-type-board-cell">{{ deviceType.board || '-' }}</td>
                    <td class="device-type-agent-cell">
                      <div v-if="deviceTypeEdits[deviceType.id]" class="agent-select-wrapper">
                        <select
                          :value="getAgentSelectValue(deviceTypeEdits[deviceType.id], deviceType.id)"
                          class="agent-select"
                          @focus="handleAgentSelectFocus"
                          @click="handleAgentSelectFocus"
                          @change="handleAgentChange($event, deviceType.id)"
                        >
                          <!-- 如果没有选中ID，但有default_agent_name，使用占位值显示名称 -->
                          <option 
                            v-if="!deviceTypeEdits[deviceType.id].default_agent_id && deviceTypeEdits[deviceType.id].default_agent_name" 
                            :value="`__placeholder__${deviceType.id}`"
                          >
                            {{ deviceTypeEdits[deviceType.id].default_agent_name }}
                          </option>
                          <!-- 如果既没有ID也没有名称，显示提示 -->
                          <option v-else-if="!deviceTypeEdits[deviceType.id].default_agent_id" value="">
                            请选择智能体
                          </option>
                          <!-- 加载中提示 -->
                          <option
                            v-if="loadingAgents && !deviceTypeEdits[deviceType.id].default_agent_id"
                            value=""
                            disabled
                          >
                            加载中...
                          </option>
                          <!-- 智能体列表选项 -->
                          <option
                            v-for="agent in agents"
                            :key="agent.id"
                            :value="agent.id"
                          >
                            {{ agent.agent_name }}
                          </option>
                        </select>
              </div>
                    </td>
                    <td class="device-type-expire-cell">
                      {{ formatExpireDate(deviceType.benefit_expire_at) }}
                    </td>
                    <td class="device-type-status-cell">
                      <select
                        v-if="deviceTypeEdits[deviceType.id]"
                        v-model="deviceTypeEdits[deviceType.id].status"
                        class="status-select"
                        :class="getStatusClass(deviceTypeEdits[deviceType.id].status)"
                      >
                        <option :value="true">启用</option>
                        <option :value="false">禁用</option>
                      </select>
                    </td>
                    <td class="device-type-action-cell">
                      <div class="action-buttons">
                        <button
                          @click="handleViewDevices(deviceType.id, deviceType.name)"
                          class="btn btn-secondary view-device-btn"
                        >
                          查看设备
                        </button>
                        <button
                          @click="handleUpdateDeviceType(brand.id, deviceType.id)"
                          class="btn btn-primary submit-btn"
                          :disabled="savingDeviceTypes[deviceType.id] || !deviceTypeEdits[deviceType.id]"
                        >
                          {{ savingDeviceTypes[deviceType.id] ? '保存中...' : '保存' }}
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 添加/编辑品牌模态框 -->
    <div v-if="showAddBrandModal || showEditBrandModal" class="modal-overlay" @click.self="closeBrandModal">
      <div class="modal-content">
        <h2 class="modal-title">{{ showEditBrandModal ? '编辑品牌' : '添加品牌' }}</h2>
        
        <form @submit.prevent="handleSaveBrand" class="modal-form">
          <div class="form-group">
            <label class="form-label">品牌名称</label>
            <input
              v-model="brandFormData.brand_name"
              type="text"
              class="input-field"
              placeholder="请输入品牌名称"
              required
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">品牌描述</label>
            <textarea
              v-model="brandFormData.brand_description"
              class="input-field textarea-field"
              placeholder="请输入品牌描述（可选）"
              rows="4"
            ></textarea>
          </div>
          
          <div class="modal-actions">
            <button type="button" @click="closeBrandModal" class="btn btn-secondary">
              取消
            </button>
            <button type="submit" class="btn btn-primary" :disabled="savingBrand">
              {{ savingBrand ? '保存中...' : '保存' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- 添加设备类型模态框 -->
    <div v-if="showAddDeviceTypeModal" class="modal-overlay" @click.self="closeDeviceTypeModal">
      <div class="modal-content">
        <h2 class="modal-title">添加设备类型</h2>
        
        <form @submit.prevent="handleSaveDeviceType" class="modal-form">
          <div class="form-group">
            <label class="form-label">设备类型名称 <span class="required">*</span></label>
            <input
              v-model="deviceTypeFormData.name"
              type="text"
              class="input-field"
              placeholder="请输入设备类型名称"
              required
              maxlength="100"
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">板型</label>
            <input
              v-model="deviceTypeFormData.board"
              type="text"
              class="input-field"
              placeholder="请输入板型（可选，如：esp32-s3）"
              maxlength="50"
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">客户权益ID <span class="required">*</span></label>
            <input
              v-model="deviceTypeFormData.client_benefit_id"
              type="number"
              class="input-field"
              placeholder="请输入客户权益ID"
              required
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">默认智能体ID <span class="required">*</span></label>
            <input
              v-model="deviceTypeFormData.default_agent_id"
              type="text"
              class="input-field"
              placeholder="请输入默认智能体ID"
              required
              maxlength="32"
            />
          </div>
          
          <div class="modal-actions">
            <button type="button" @click="closeDeviceTypeModal" class="btn btn-secondary">
              取消
            </button>
            <button type="submit" class="btn btn-primary" :disabled="savingDeviceType">
              {{ savingDeviceType ? '保存中...' : '保存' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- 图片预览模态框 -->
    <div v-if="previewImageUrl" class="image-preview-overlay" @click="closeImagePreview">
      <div class="image-preview-container" @click.stop>
        <button class="image-preview-close" @click="closeImagePreview" title="关闭">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </button>
        <img :src="getAvatarUrl(previewImageUrl)" alt="品牌图标预览" class="image-preview-img" />
      </div>
    </div>

    <!-- 设备列表浮窗 -->
    <div v-if="showDeviceListModal" class="device-list-modal-overlay" @click.self="closeDeviceListModal">
      <div class="device-list-modal-content">
        <div class="device-list-modal-header">
          <h2 class="device-list-modal-title">{{ currentDeviceTypeName }} - 设备列表</h2>
          <button class="device-list-modal-close" @click="closeDeviceListModal" title="关闭">
            <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </button>
        </div>
        <div class="device-list-modal-body">
          <div v-if="loadingDevices" class="device-list-loading">
            加载中...
          </div>
          <div v-else-if="deviceList.length === 0" class="device-list-empty">
            暂无设备
          </div>
          <div v-else class="device-list-table-container">
            <table class="device-list-table">
              <thead>
                <tr>
                  <th>设备名称</th>
                  <th>MAC地址</th>
                  <th>序列号</th>
                  <th>开发板</th>
                  <th>启用状态</th>
                  <th>激活状态</th>
                  <th>最后连接时间</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="device in deviceList" :key="device.id">
                  <td>{{ device.name || '-' }}</td>
                  <td>{{ device.mac_address || '-' }}</td>
                  <td>{{ device.sn || '-' }}</td>
                  <td>{{ device.board || '-' }}</td>
                  <td>
                    <span :class="['status-badge', device.enabled ? 'status-enabled' : 'status-disabled']">
                      {{ device.enabled ? '启用' : '禁用' }}
                    </span>
                  </td>
                  <td>
                    <span :class="['status-badge', device.is_activated ? 'status-activated' : 'status-not-activated']">
                      {{ device.is_activated ? '已激活' : '未激活' }}
                    </span>
                  </td>
                  <td>{{ formatDateTime(device.last_connected_at) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { brandApi, deviceTypeApi, agentApi, deviceApi } from '@/api'
import { hasToken } from '@/utils/auth'
import { success, error } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { getAvatarUrl } from '@/utils/avatar'
import UserAccount from '@/components/UserAccount.vue'

const router = useRouter()

const vendorId = ref('MFR2024001') // TODO: 从登录信息中获取
const loading = ref(false)
const brands = ref([])
const expandedBrands = ref([])
const deviceTypes = ref({}) // { brandId: [deviceTypes] }
const loadingDeviceTypes = ref({}) // { brandId: boolean }
const agents = ref([]) // 智能体列表
const agentsLoaded = ref(false) // 智能体列表是否已加载
const loadingAgents = ref(false) // 是否正在加载智能体列表
const deviceTypeEdits = ref({}) // { deviceTypeId: { default_agent_id, default_agent_name, status } }
const savingDeviceTypes = ref({}) // { deviceTypeId: boolean }

const showAddBrandModal = ref(false)
const showEditBrandModal = ref(false)
const editingBrand = ref(null)
const savingBrand = ref(false)

const showAddDeviceTypeModal = ref(false)
const currentBrandForDeviceType = ref(null)
const savingDeviceType = ref(false)

const previewImageUrl = ref('')

const showDeviceListModal = ref(false)
const currentDeviceTypeId = ref(null)
const currentDeviceTypeName = ref('')
const deviceList = ref([])
const loadingDevices = ref(false)

const brandFormData = ref({
  brand_name: '',
  brand_description: ''
})

const deviceTypeFormData = ref({
  name: '',
  board: '',
  client_benefit_id: '',
  default_agent_id: ''
})

const loadBrands = async () => {
  loading.value = true
  try {
    const response = await brandApi.getClientBrandList()
    // API 返回格式: { list: [...], meta: {...} }
    brands.value = response?.list || []
  } catch (error) {
    console.error('加载品牌列表失败:', error)
    error('加载品牌列表失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 加载智能体列表（懒加载）
const loadAgents = async () => {
  if (agentsLoaded.value || loadingAgents.value) {
    return
  }
  
  loadingAgents.value = true
  try {
    const response = await agentApi.getAgentList({
      page: 1,
      page_size: 100
    })
    agents.value = response.list || []
    agentsLoaded.value = true
    
    // 如果有设备类型使用了default_agent_name，现在尝试匹配ID
    Object.keys(deviceTypeEdits.value).forEach(deviceTypeId => {
      const edit = deviceTypeEdits.value[deviceTypeId]
      if (edit.default_agent_name && !edit.default_agent_id) {
        // 尝试通过名称匹配智能体ID
        const matchedAgent = agents.value.find(
          agent => agent.agent_name === edit.default_agent_name
        )
        if (matchedAgent) {
          edit.default_agent_id = matchedAgent.id
          // 匹配成功后，下拉框会自动显示对应的智能体名称（因为v-model绑定的是ID）
        }
      }
    })
  } catch (error) {
    console.error('加载智能体列表失败:', error)
    agents.value = []
  } finally {
    loadingAgents.value = false
  }
}

// 获取智能体下拉框的当前值
const getAgentSelectValue = (editData, deviceTypeId) => {
  if (!editData) return ''
  
  // 如果有选中的ID，返回ID
  if (editData.default_agent_id) {
    return editData.default_agent_id
  }
  
  // 如果没有ID但有default_agent_name，返回占位值
  if (editData.default_agent_name) {
    return `__placeholder__${deviceTypeId}`
  }
  
  // 如果既没有ID也没有名称，返回空字符串
  return ''
}

// 处理智能体选择变化
const handleAgentChange = (event, deviceTypeId) => {
  const selectedValue = event.target.value
  const edit = deviceTypeEdits.value[deviceTypeId]
  
  if (!edit) return
  
  // 如果选择的是占位值，保持default_agent_id为空
  if (selectedValue.startsWith('__placeholder__')) {
    edit.default_agent_id = ''
    // 保持default_agent_name不变
  } else if (selectedValue === '') {
    // 如果选择的是空值（"请选择智能体"），清空ID和名称
    edit.default_agent_id = ''
    edit.default_agent_name = ''
  } else {
    // 如果选择了真实的智能体ID，更新default_agent_id
    edit.default_agent_id = selectedValue
    // 更新default_agent_name为对应的名称
    const selectedAgent = agents.value.find(a => a.id === selectedValue)
    if (selectedAgent) {
      edit.default_agent_name = selectedAgent.agent_name
    }
  }
}

// 处理智能体下拉框聚焦事件（懒加载）
const handleAgentSelectFocus = async () => {
  if (!agentsLoaded.value) {
    await loadAgents()
    // loadAgents 函数会自动匹配所有设备类型的 default_agent_name 到 ID
  }
}

const loadDeviceTypes = async (brandId) => {
  if (deviceTypes.value[brandId]) {
    // 已经加载过，直接返回
    return
  }

  loadingDeviceTypes.value[brandId] = true
  try {
    // 确保在加载设备类型之前，智能体列表已经加载（如果可能的话）
    // 这样可以避免预检请求的时序问题
    if (!agentsLoaded.value && !loadingAgents.value) {
      // 尝试预加载智能体列表，但不阻塞设备类型加载
      loadAgents().catch(() => {
        // 如果加载失败，不影响设备类型加载
        console.warn('预加载智能体列表失败，将在用户点击时加载')
      })
    }
    
    const response = await deviceTypeApi.getDeviceTypeList(brandId)
    // API 返回格式: { list: [...], meta: {...} }
    const types = response?.list || []
    deviceTypes.value[brandId] = types
    
    // 初始化编辑状态
    types.forEach(type => {
      // status可能是boolean或undefined，如果是undefined则设为'pending'
      let statusValue = 'pending'
      if (type.status === true) {
        statusValue = true
      } else if (type.status === false) {
        statusValue = false
      }
      
      // 如果有default_agent_name，先存储名称，然后尝试匹配ID
      let defaultAgentId = type.default_agent_id || ''
      const defaultAgentName = type.default_agent_name || ''
      
      // 如果智能体列表已加载，尝试通过名称匹配ID
      if (defaultAgentName && !defaultAgentId && agentsLoaded.value) {
        const matchedAgent = agents.value.find(
          agent => agent.agent_name === defaultAgentName
        )
        if (matchedAgent) {
          defaultAgentId = matchedAgent.id
        }
      }
      
      deviceTypeEdits.value[type.id] = {
        default_agent_id: defaultAgentId,
        default_agent_name: defaultAgentName,
        status: statusValue
      }
    })
  } catch (error) {
    console.error('加载设备类型列表失败:', error)
    deviceTypes.value[brandId] = []
  } finally {
    loadingDeviceTypes.value[brandId] = false
  }
}

const toggleBrand = async (brandId) => {
  const index = expandedBrands.value.indexOf(brandId)
  if (index > -1) {
    expandedBrands.value.splice(index, 1)
  } else {
    expandedBrands.value.push(brandId)
    // 展开时加载设备类型
    await loadDeviceTypes(brandId)
  }
}

const handleAddDeviceType = (brand) => {
  currentBrandForDeviceType.value = brand
  deviceTypeFormData.value = {
    name: '',
    board: '',
    client_benefit_id: '',
    default_agent_id: ''
  }
  showAddDeviceTypeModal.value = true
}

const handleEditBrand = (brand) => {
  editingBrand.value = brand
  brandFormData.value = {
    brand_name: brand.brand_name || '',
    brand_description: brand.brand_description || ''
  }
  showEditBrandModal.value = true
}

const handleDeleteBrand = async (id) => {
  const confirmed = await confirm('确定要删除该品牌吗？')
  if (!confirmed) {
    return
  }
  try {
    await brandApi.deleteBrand(id)
    success('删除成功')
    await loadBrands()
    // 清除该品牌的设备类型缓存
    delete deviceTypes.value[id]
    const index = expandedBrands.value.indexOf(id)
    if (index > -1) {
      expandedBrands.value.splice(index, 1)
    }
  } catch (error) {
    console.error('删除品牌失败:', error)
    error('删除失败: ' + (error.message || '未知错误'))
  }
}

const handleSaveBrand = async () => {
  if (!brandFormData.value.brand_name) {
    error('请输入品牌名称')
    return
  }
  
  savingBrand.value = true
  try {
    if (showEditBrandModal.value && editingBrand.value) {
      await brandApi.updateBrand(editingBrand.value.id, brandFormData.value)
      success('更新成功')
    } else {
      await brandApi.createBrand(brandFormData.value)
      success('添加成功')
    }
    
    closeBrandModal()
    await loadBrands()
  } catch (error) {
    console.error('保存品牌失败:', error)
    error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    savingBrand.value = false
  }
}

const handleSaveDeviceType = async () => {
  if (!deviceTypeFormData.value.name) {
    error('请输入设备类型名称')
    return
  }
  
  if (!deviceTypeFormData.value.client_benefit_id) {
    error('请选择客户权益')
    return
  }
  
  if (!deviceTypeFormData.value.default_agent_id) {
    error('请输入默认智能体ID')
    return
  }
  
  if (!currentBrandForDeviceType.value) {
    error('品牌信息错误')
    return
  }
  
  savingDeviceType.value = true
  try {
    // 构建请求数据，包含brand_id
    const requestData = {
      brand_id: currentBrandForDeviceType.value.id,
      name: deviceTypeFormData.value.name,
      client_benefit_id: parseInt(deviceTypeFormData.value.client_benefit_id),
      default_agent_id: deviceTypeFormData.value.default_agent_id,
      ...(deviceTypeFormData.value.board && { board: deviceTypeFormData.value.board })
    }
    
    await deviceTypeApi.createDeviceType(requestData)
    success('添加成功')
    closeDeviceTypeModal()
    // 重新加载该品牌的设备类型
    const brandId = currentBrandForDeviceType.value.id
    delete deviceTypes.value[brandId]
    await loadDeviceTypes(brandId)
    // 更新品牌列表中的设备类型数量
    const brand = brands.value.find(b => b.id === brandId)
    if (brand) {
      brand.device_type_count = (brand.device_type_count || 0) + 1
    }
  } catch (error) {
    console.error('保存设备类型失败:', error)
    error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    savingDeviceType.value = false
  }
}

// 格式化到期时间
const formatExpireDate = (dateString) => {
  if (!dateString) {
    return '-'
  }
  try {
    const date = new Date(dateString)
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    return `${year}-${month}-${day}`
  } catch (error) {
    console.error('日期格式化失败:', error)
    return '-'
  }
}

// 获取状态类名
const getStatusClass = (status) => {
  if (status === true) return 'status-enabled'
  if (status === false) return 'status-disabled'
  return 'status-pending'
}

// 更新设备类型
const handleUpdateDeviceType = async (brandId, deviceTypeId) => {
  const editData = deviceTypeEdits.value[deviceTypeId]
  if (!editData) {
    return
  }
  
  savingDeviceTypes.value[deviceTypeId] = true
  try {
    // 构建更新数据，status如果是'pending'则不传，否则传boolean值
    const updateData = {
      default_agent_id: editData.default_agent_id || ''
    }
    
    // 只有当status不是'pending'时才添加status字段
    if (editData.status !== 'pending') {
      updateData.status = editData.status
    }
    
    await deviceTypeApi.updateDeviceType(deviceTypeId, updateData)
    success('更新成功')
    
    // 重新加载设备类型列表
    delete deviceTypes.value[brandId]
    await loadDeviceTypes(brandId)
  } catch (error) {
    console.error('更新设备类型失败:', error)
    error('更新失败: ' + (error.message || '未知错误'))
  } finally {
    savingDeviceTypes.value[deviceTypeId] = false
  }
}

const handleGoToAgents = () => {
  router.push('/vendor/agents')
}

// 处理图标加载错误
const handleIconError = (event) => {
  // 图标加载失败时隐藏图片
  event.target.style.display = 'none'
}

// 处理图标点击，显示大图预览
const handleIconClick = (iconUrl) => {
  if (iconUrl) {
    previewImageUrl.value = iconUrl
  }
}

// 关闭图片预览
const closeImagePreview = () => {
  previewImageUrl.value = ''
}

// 查看设备列表
const handleViewDevices = async (deviceTypeId, deviceTypeName) => {
  currentDeviceTypeId.value = deviceTypeId
  currentDeviceTypeName.value = deviceTypeName
  showDeviceListModal.value = true
  deviceList.value = []
  loadingDevices.value = true
  
  try {
    const response = await deviceApi.getClientDeviceList({
      device_model_id: deviceTypeId,
      page: 1,
      page_size: 100
    })
    deviceList.value = response?.list || []
  } catch (error) {
    console.error('加载设备列表失败:', error)
    error('加载设备列表失败: ' + (error.message || '未知错误'))
    deviceList.value = []
  } finally {
    loadingDevices.value = false
  }
}

// 关闭设备列表浮窗
const closeDeviceListModal = () => {
  showDeviceListModal.value = false
  currentDeviceTypeId.value = null
  currentDeviceTypeName.value = ''
  deviceList.value = []
}

// 格式化日期时间
const formatDateTime = (dateString) => {
  if (!dateString) {
    return '-'
  }
  try {
    const date = new Date(dateString)
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    const hours = String(date.getHours()).padStart(2, '0')
    const minutes = String(date.getMinutes()).padStart(2, '0')
    const seconds = String(date.getSeconds()).padStart(2, '0')
    return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
  } catch (error) {
    console.error('日期时间格式化失败:', error)
    return '-'
  }
}

const closeBrandModal = () => {
  showAddBrandModal.value = false
  showEditBrandModal.value = false
  editingBrand.value = null
  brandFormData.value = {
    brand_name: '',
    brand_description: ''
  }
}

const closeDeviceTypeModal = () => {
  showAddDeviceTypeModal.value = false
  currentBrandForDeviceType.value = null
  deviceTypeFormData.value = {
    name: '',
    board: '',
    client_benefit_id: '',
    default_agent_id: ''
  }
}


onMounted(() => {
  if (!hasToken()) {
    router.push('/vendor/login')
    return
  }
  // 智能体列表改为懒加载，不在初始化时加载
  loadBrands()
})
</script>

<style scoped>
.dashboard-container {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.dashboard-header {
  background: white;
  padding: 20px 30px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 20px;
}

.dashboard-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.vendor-id {
  font-size: 14px;
  color: #666;
  padding: 4px 12px;
  background: #f1f3f4;
  border-radius: 4px;
}


.dashboard-main {
  padding: 30px;
  max-width: 1200px;
  margin: 0 auto;
}

.toolbar {
  margin-bottom: 24px;
  display: flex;
  justify-content: flex-end;
  align-items: center;
}

.toolbar-right {
  display: flex;
  gap: 12px;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #999;
  font-size: 16px;
}

.brand-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.brand-item {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.brand-header {
  display: flex;
  align-items: center;
  padding: 16px 20px;
  cursor: pointer;
  transition: background-color 0.3s;
  gap: 12px;
}

.brand-header:hover {
  background-color: #f8f9fa;
}

.chevron-icon {
  width: 20px;
  height: 20px;
  color: #666;
  transition: transform 0.3s;
  flex-shrink: 0;
}

.chevron-icon.expanded {
  transform: rotate(90deg);
}

.brand-name {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  flex: 1;
}

.brand-icon {
  width: 36px;
  height: 36px;
  object-fit: contain;
  border-radius: 4px;
  flex-shrink: 0;
  cursor: pointer;
  transition: transform 0.2s, opacity 0.2s;
}

.brand-icon:hover {
  transform: scale(1.1);
  opacity: 0.8;
}

.device-count {
  font-size: 14px;
  color: #666;
  margin-left: auto;
  margin-right: 12px;
}

.brand-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
  background: transparent;
}

.add-device-btn {
  color: #667eea;
}

.add-device-btn:hover {
  background-color: #f0f4ff;
}

.add-device-btn svg {
  width: 16px;
  height: 16px;
}

.edit-btn,
.delete-btn {
  padding: 6px;
  color: #666;
}

.edit-btn:hover {
  background-color: #f0f4ff;
  color: #667eea;
}

.delete-btn:hover {
  background-color: #fff5f5;
  color: #ea4335;
}

.edit-btn svg,
.delete-btn svg {
  width: 18px;
  height: 18px;
}

.device-types-container {
  padding: 0 20px 20px 20px;
  border-top: 1px solid #e8eaed;
  background-color: #fafafa;
}

.loading-device-types,
.empty-device-types {
  text-align: center;
  padding: 40px 20px;
  color: #999;
  font-size: 14px;
}

.device-types-table {
  padding-top: 16px;
  overflow-x: auto;
}

.device-type-table {
  width: 100%;
  border-collapse: collapse;
  background: white;
  border-radius: 8px;
  overflow: hidden;
}

.device-type-table thead {
  background-color: #f5f5f5;
}

.device-type-table th {
  padding: 12px 16px;
  text-align: left;
  font-size: 14px;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #e8eaed;
}

.device-type-table td {
  padding: 16px;
  border-bottom: 1px solid #e8eaed;
  font-size: 14px;
  color: #333;
}

.device-type-table tbody tr:hover {
  background-color: #fafafa;
}

.device-type-table tbody tr:last-child td {
  border-bottom: none;
}

.device-type-name-cell {
  font-weight: 500;
  min-width: 150px;
}

.device-type-board-cell {
  color: #666;
  min-width: 120px;
}

.device-type-agent-cell {
  min-width: 200px;
}

.device-type-expire-cell {
  color: #666;
  min-width: 120px;
}

.agent-select-wrapper {
  position: relative;
}

.agent-select {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  background: white;
  color: #333;
  cursor: pointer;
  transition: border-color 0.3s;
}

.agent-select:focus {
  outline: none;
  border-color: #667eea;
}

.device-type-status-cell {
  min-width: 120px;
}

.status-select {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  background: white;
  color: #333;
  cursor: pointer;
  transition: border-color 0.3s;
}

.status-select:focus {
  outline: none;
  border-color: #667eea;
}

.status-select.status-enabled {
  background-color: #e8f5e9;
  border-color: #4caf50;
  color: #2e7d32;
}

.status-select.status-disabled {
  background-color: #ffebee;
  border-color: #f44336;
  color: #c62828;
}

.status-select.status-pending {
  background-color: #fff3e0;
  border-color: #ff9800;
  color: #e65100;
}

.device-type-action-cell {
  min-width: 100px;
}

.submit-btn {
  padding: 8px 16px;
  font-size: 13px;
}

.required {
  color: #ea4335;
}

/* 模态框样式 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  padding: 24px;
  min-width: 500px;
  max-width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 24px;
}

.modal-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-label {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.input-field {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  transition: border-color 0.3s;
}

.input-field:focus {
  outline: none;
  border-color: #667eea;
}

.textarea-field {
  resize: vertical;
  font-family: inherit;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 24px;
}

/* 通用按钮样式 */
.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-primary {
  background-color: #667eea;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #5568d3;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background-color: #f1f3f4;
  color: #333;
}

.btn-secondary:hover {
  background-color: #e8eaed;
}

.view-device-btn {
  margin-right: 8px;
}

.action-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 设备列表浮窗 */
.device-list-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 10000;
  animation: fadeIn 0.3s ease;
}

.device-list-modal-content {
  background: white;
  border-radius: 12px;
  width: 90%;
  max-width: 1200px;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
  animation: slideUp 0.3s ease;
}

@keyframes slideUp {
  from {
    transform: translateY(20px);
    opacity: 0;
  }
  to {
    transform: translateY(0);
    opacity: 1;
  }
}

.device-list-modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #e8eaed;
}

.device-list-modal-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.device-list-modal-close {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  border-radius: 50%;
  cursor: pointer;
  display: flex;
  justify-content: center;
  align-items: center;
  transition: background-color 0.2s;
  color: #666;
}

.device-list-modal-close:hover {
  background-color: #f1f3f4;
}

.device-list-modal-close svg {
  width: 20px;
  height: 20px;
}

.device-list-modal-body {
  padding: 24px;
  overflow-y: auto;
  flex: 1;
}

.device-list-loading,
.device-list-empty {
  text-align: center;
  padding: 60px 20px;
  color: #999;
  font-size: 16px;
}

.device-list-table-container {
  overflow-x: auto;
}

.device-list-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.device-list-table thead {
  background-color: #f8f9fa;
}

.device-list-table th {
  padding: 12px 16px;
  text-align: left;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #e8eaed;
  white-space: nowrap;
}

.device-list-table td {
  padding: 12px 16px;
  border-bottom: 1px solid #e8eaed;
  color: #666;
}

.device-list-table tbody tr:hover {
  background-color: #f8f9fa;
}

.status-badge {
  display: inline-block;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.status-enabled {
  background-color: #d4edda;
  color: #155724;
}

.status-badge.status-disabled {
  background-color: #f8d7da;
  color: #721c24;
}

.status-badge.status-activated {
  background-color: #d1ecf1;
  color: #0c5460;
}

.status-badge.status-not-activated {
  background-color: #fff3cd;
  color: #856404;
}

/* 图片预览模态框 */
.image-preview-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.8);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 10000;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.image-preview-container {
  position: relative;
  max-width: 90vw;
  max-height: 90vh;
  display: flex;
  justify-content: center;
  align-items: center;
}

.image-preview-close {
  position: absolute;
  top: -40px;
  right: 0;
  width: 32px;
  height: 32px;
  border: none;
  background: rgba(255, 255, 255, 0.9);
  border-radius: 50%;
  cursor: pointer;
  display: flex;
  justify-content: center;
  align-items: center;
  transition: background-color 0.2s;
  z-index: 10001;
}

.image-preview-close:hover {
  background: rgba(255, 255, 255, 1);
}

.image-preview-close svg {
  width: 20px;
  height: 20px;
  color: #333;
}

.image-preview-img {
  max-width: 100%;
  max-height: 90vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
  animation: zoomIn 0.3s ease;
}

@keyframes zoomIn {
  from {
    transform: scale(0.9);
    opacity: 0;
  }
  to {
    transform: scale(1);
    opacity: 1;
  }
}
</style>
