<template>
  <div class="super-dashboard">
    <header class="dashboard-header">
      <h1 class="dashboard-title">Buddy AI超级管理系统</h1>
      <div class="header-actions">
        <button @click="goToAuditCenter" class="audit-btn">
          <svg class="btn-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z" fill="currentColor"/>
          </svg>
          智能体审核
        </button>
        <AdminAccountMenu />
      </div>
    </header>
    
    <div class="dashboard-content">
      <div class="table-container">
        <div class="toolbar">
          <div class="search-wrapper">
            <svg class="search-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z" fill="currentColor"/>
            </svg>
            <input
              v-model="searchQuery"
              type="text"
              class="search-input"
              placeholder="搜索厂商名称"
              @input="handleSearchInput"
            />
          </div>
          <div class="toolbar-actions">
            <button @click="showDeviceSearchModal = true" class="btn btn-secondary">
              <svg class="btn-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z" fill="currentColor"/>
              </svg>
              查询设备
            </button>
            <button @click="showBenefitModal = true" class="btn btn-secondary">
              <svg class="btn-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z" fill="currentColor"/>
              </svg>
              权益管理
            </button>
            <button @click="showVoiceModal = true" class="btn btn-secondary">
              <svg class="btn-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 14c1.66 0 2.99-1.34 2.99-3L15 5c0-1.66-1.34-3-3-3S9 3.34 9 5v6c0 1.66 1.34 3 3 3zm5.3-3c0 3-2.54 5.1-5.3 5.1S6.7 14 6.7 11H5c0 3.41 2.72 6.23 6 6.72V21h2v-3.28c3.28-.48 6-3.3 6-6.72h-1.7z" fill="currentColor"/>
              </svg>
              音色管理
            </button>
          <button @click="showAddModal = true" class="btn btn-primary">
            + 添加厂商
          </button>
          </div>
        </div>
        
        <table class="data-table">
          <thead>
            <tr>
              <th style="width: 50px;">
                <input
                  type="checkbox"
                  :checked="isAllSelected"
                  @change="toggleSelectAll"
                />
              </th>
              <th style="width: 80px;">厂商ID</th>
              <th style="width: 150px;">厂商名称</th>
              <th style="width: 150px;">品牌</th>
              <th style="width: 150px;">设备类型</th>
              <th style="width: 100px;">权限</th>
              <th style="width: 100px;">会员时长</th>
              <th style="width: 120px;">到期日期</th>
              <th style="width: 80px;">对话次数</th>
              <th style="width: 80px;">状态</th>
              <th style="width: 130px;">操作</th>
            </tr>
          </thead>
          <tbody>
            <template v-if="loading">
              <tr>
                <td colspan="11" style="text-align: center; padding: 40px;">
                  加载中...
                </td>
              </tr>
            </template>
            <template v-else-if="filteredVendors.length === 0">
              <tr>
                <td colspan="11" style="text-align: center; padding: 40px; color: #999;">
                  暂无数据
                </td>
              </tr>
            </template>
            <template v-else>
              <template v-for="vendor in filteredVendors" :key="vendor.id">
                <!-- 第一层：厂商行 -->
                <tr
                  class="vendor-row"
              :class="{ 'selected-row': selectedVendors.includes(vendor.id) }"
            >
              <td>
                <input
                  type="checkbox"
                  :checked="selectedVendors.includes(vendor.id)"
                  @change="toggleVendor(vendor.id)"
                />
              </td>
              <td>
                <span class="vendor-id-text">{{ vendor.id }}</span>
              </td>
              <td>{{ vendor.name || '-' }}</td>
              <td>
                    <div class="expandable-cell-wrapper">
                      <div class="expandable-cell" @click="toggleBrands(vendor.id)">
                        <svg
                          :class="['chevron-icon', { expanded: expandedBrands[vendor.id] }]"
                          viewBox="0 0 24 24"
                          fill="none"
                          xmlns="http://www.w3.org/2000/svg"
                        >
                          <path d="M9 18l6-6-6-6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        </svg>
                        <span>{{ vendor.brandCount || 0 }}个品牌</span>
                      </div>
                  <button
                        v-if="expandedBrands[vendor.id]"
                        @click.stop="handleAddBrand(vendor.id)"
                        class="add-btn"
                        title="添加品牌"
                      >
                      +
                      </button>
                    </div>
                  </td>
                  <td>
                    <div class="expandable-cell" @click="toggleBrands(vendor.id)">
                      <span>{{ vendor.deviceTypeCount || 0 }}个设备类型</span>
                    </div>
                  </td>
                  <td colspan="5" class="description-cell">{{ truncateText(vendor.clientDescription, 100) || '-' }}</td>
                </tr>
                
                <!-- 第二层：品牌行（展开时显示） -->
                <template v-if="expandedBrands[vendor.id]">
                  <tr v-if="loadingBrands[vendor.id]" class="brand-row">
                    <td colspan="11" style="text-align: center; padding: 20px; color: #999;">
                      加载品牌中...
                    </td>
                  </tr>
                  <template v-else-if="getBrandsForVendor(vendor.id).length === 0">
                    <tr class="brand-row">
                      <td colspan="11" style="text-align: center; padding: 20px; color: #999;">
                        暂无品牌数据
                      </td>
                    </tr>
                  </template>
                  <template v-else>
                    <template v-for="brand in getBrandsForVendor(vendor.id)" :key="brand.id">
                    <tr class="brand-row">
                      <td class="brand-indent-cell">
                        <div class="indent-marker"></div>
                      </td>
                      <td colspan="2"></td>
                      <td>
                        <div class="expandable-cell" @click="toggleDeviceTypes(brand.id)">
                          <svg
                            :class="['chevron-icon', { expanded: expandedDeviceTypes[brand.id] }]"
                            viewBox="0 0 24 24"
                            fill="none"
                            xmlns="http://www.w3.org/2000/svg"
                          >
                            <path d="M9 18l6-6-6-6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                    </svg>
                          <span>{{ brand.brand_name }}</span>
                        </div>
                      </td>
                      <td>
                        <div class="expandable-cell-wrapper">
                          <div class="expandable-cell" @click="toggleDeviceTypes(brand.id)">
                            <span>{{ brand.device_type_count || 0 }}个设备类型</span>
                          </div>
                          <button
                            v-if="expandedDeviceTypes[brand.id]"
                            @click.stop="handleAddDeviceType(brand.id, vendor.id)"
                            class="add-btn"
                            title="添加设备类型"
                          >
                          +
                  </button>
                </div>
              </td>
                      <td colspan="5" class="description-cell">{{ truncateText(brand.brand_description, 100) || '-' }}</td>
                    </tr>
                    
                    <!-- 第三层：设备类型行（展开时显示） -->
                    <template v-if="expandedDeviceTypes[brand.id]">
                      <tr v-if="loadingDeviceTypes[brand.id]" class="device-type-row">
                        <td colspan="11" style="text-align: center; padding: 20px; color: #999;">
                          加载设备类型中...
                        </td>
                      </tr>
                      <template v-else-if="getDeviceTypesForBrand(brand.id).length === 0">
                        <tr class="device-type-row">
                          <td colspan="11" style="text-align: center; padding: 20px; color: #999;">
                            暂无设备类型数据
                          </td>
                        </tr>
                      </template>
                      <template v-else>
                      <tr
                        v-for="deviceType in getDeviceTypesForBrand(brand.id)"
                        :key="deviceType.id"
                        class="device-type-row"
                        :class="{ 'selected-row': selectedVendors.includes(`${vendor.id}-${brand.id}-${deviceType.id}`) }"
                      >
                        <td class="device-type-indent-cell">
                          <input
                            type="checkbox"
                            :checked="selectedVendors.includes(`${vendor.id}-${brand.id}-${deviceType.id}`)"
                            @change="toggleDeviceType(`${vendor.id}-${brand.id}-${deviceType.id}`)"
                          />
                        </td>
                        <td colspan="3"></td>
                        <td>{{ deviceType.device_type_name }}</td>
              <td>
                          <span :class="getPermissionTagClass(deviceType.benefit?.benefit_name)">
                            {{ deviceType.benefit?.benefit_name || '-' }}
                </span>
              </td>
                        <td>{{ formatDuration(deviceType.benefit?.benefit_duration_months) }}</td>
                        <td>{{ formatDate(deviceType.benefit?.benefit_expire_at) }}</td>
                        <td>{{ deviceType.benefit?.benefit_quota || 0 }}</td>
              <td>
                          <span :class="getStatusTagClass(mapStatusToText(deviceType.benefit?.status))">
                            {{ mapStatusToText(deviceType.benefit?.status) }}
                </span>
              </td>
              <td>
                <div class="action-buttons">
                <button
                    @click="handleShowDevices(deviceType.id)"
                    class="action-btn device-btn"
                    title="查看设备"
                  >
                    设备
                  </button>
                  <button
                    @click="handleEditDeviceType(deviceType)"
                  class="edit-btn"
                    title="编辑设备类型"
                >
                  <svg class="icon-edit" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <path d="M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04c.39-.39.39-1.02 0-1.41l-2.34-2.34c-.39-.39-1.02-.39-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z" fill="currentColor"/>
                  </svg>
                </button>
                </div>
              </td>
            </tr>
                      </template>
                    </template>
                    </template>
                  </template>
                </template>
              </template>
            </template>
          </tbody>
        </table>
        
        <div class="table-footer">
          <div class="footer-left">
            <label class="select-all-label">
              <input
                type="checkbox"
                :checked="isAllSelected"
                @change="toggleSelectAll"
              />
              全选
            </label>
            <button @click="handleEnable" class="btn btn-secondary">启用</button>
            <button @click="handleDisable" class="btn btn-secondary">禁用</button>
            <button @click="handleDelete" class="btn btn-danger">删除</button>
          </div>
          <div class="footer-right">
            <span class="total-count">共{{ totalCount }}条</span>
            <div class="pagination">
              <button
                @click="loadClients(currentPage - 1, searchQuery)"
                class="pagination-btn"
                :disabled="currentPage === 1 || loading"
              >
                &lt;
              </button>
              <button
                v-for="page in totalPages"
                :key="page"
                @click="loadClients(page, searchQuery)"
                :class="['pagination-btn', { active: currentPage === page }]"
                :disabled="loading"
              >
                {{ page }}
              </button>
              <button
                @click="loadClients(currentPage + 1, searchQuery)"
                class="pagination-btn"
                :disabled="currentPage === totalPages || loading"
              >
                &gt;
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 添加厂商弹窗 -->
    <AddVendorModal
      v-if="showAddModal"
      :is-edit="false"
      @close="showAddModal = false"
      @save="handleAddVendor"
    />
    
    <!-- 编辑厂商弹窗 -->
    <AddVendorModal
      v-if="showEditModal"
      :is-edit="true"
      :vendor-data="editingVendor"
      @close="showEditModal = false"
      @save="handleUpdateVendor"
    />
    
    <!-- 设备查询弹窗 -->
    <DeviceSearchModal
      v-if="showDeviceSearchModal"
      @close="showDeviceSearchModal = false"
    />
    
    <!-- 权益管理弹窗 -->
    <BenefitManagementModal
      v-if="showBenefitModal"
      @close="showBenefitModal = false"
    />
    
    <!-- 音色管理弹窗 -->
    <VoiceManagementModal
      v-if="showVoiceModal"
      @close="showVoiceModal = false"
    />
    
    <!-- 设备类型编辑弹窗 -->
    <DeviceTypeEditModal
      v-if="showDeviceTypeEditModal && selectedDeviceType"
      :device-type="selectedDeviceType"
      @close="showDeviceTypeEditModal = false"
      @success="handleDeviceTypeEditSuccess"
    />
    
    <!-- 设备列表弹窗 -->
    <DeviceListModal
      v-if="showDeviceListModal && selectedDeviceModelId"
      :device-model-id="selectedDeviceModelId"
      @close="showDeviceListModal = false"
    />
    
    <!-- 品牌添加弹窗 -->
    <AddBrandModal
      v-if="showAddBrandModal && selectedClientIdForBrand"
      :client-id="selectedClientIdForBrand"
      @close="showAddBrandModal = false"
      @success="handleBrandAddSuccess"
    />
    
    <!-- 设备类型添加弹窗 -->
    <AddDeviceTypeModal
      v-if="showAddDeviceTypeModal && selectedBrandIdForDeviceType && selectedClientIdForDeviceType"
      :brand-id="selectedBrandIdForDeviceType"
      :client-id="selectedClientIdForDeviceType"
      @close="showAddDeviceTypeModal = false"
      @success="handleDeviceTypeAddSuccess"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { clientApi, brandApi, deviceTypeApi, benefitApi } from '@/api'
import { apiToUI, uiToApiCreate, uiToApiUpdate } from '@/utils/clientDataTransform'
import toast from '@/utils/toast'
import AddVendorModal from '../../components/super/AddVendorModal.vue'
import DeviceSearchModal from '../../components/super/DeviceSearchModal.vue'
import BenefitManagementModal from '../../components/super/BenefitManagementModal.vue'
import VoiceManagementModal from '../../components/super/VoiceManagementModal.vue'
import DeviceTypeEditModal from '../../components/super/DeviceTypeEditModal.vue'
import DeviceListModal from '../../components/super/DeviceListModal.vue'
import AddBrandModal from '../../components/super/AddBrandModal.vue'
import AddDeviceTypeModal from '../../components/super/AddDeviceTypeModal.vue'
import AdminAccountMenu from '../../components/super/AdminAccountMenu.vue'

const router = useRouter()

const searchQuery = ref('')
const selectedVendors = ref([])
const showAddModal = ref(false)
const showEditModal = ref(false)
const showDeviceSearchModal = ref(false)
const showBenefitModal = ref(false)
const showVoiceModal = ref(false)
const showDeviceTypeEditModal = ref(false)
const showDeviceListModal = ref(false)
const showAddBrandModal = ref(false)
const showAddDeviceTypeModal = ref(false)
const editingVendor = ref(null)
const selectedDeviceType = ref(null)
const selectedDeviceModelId = ref(null)
const selectedDeviceTypeBrandId = ref(null) // 用于刷新设备类型列表
const selectedClientIdForBrand = ref(null) // 用于品牌添加
const selectedBrandIdForDeviceType = ref(null) // 用于设备类型添加
const selectedClientIdForDeviceType = ref(null) // 用于设备类型添加时获取智能体列表
const currentPage = ref(1)
const itemsPerPage = 10
const loading = ref(false)
const vendors = ref([])
const totalCount = ref(0)
let searchTimer = null

// 三级列表状态管理
const expandedBrands = ref({})      // { clientId: boolean }
const expandedDeviceTypes = ref({}) // { brandId: boolean }
const brandsData = ref({})          // { clientId: [brands] }
const deviceTypesData = ref({})     // { brandId: [deviceTypes] }
const loadingBrands = ref({})       // { clientId: boolean }
const loadingDeviceTypes = ref({})  // { brandId: boolean }

// 加载客户列表
const loadClients = async (page = 1, searchKeyword = '') => {
  loading.value = true
  try {
    let response
    if (searchKeyword && searchKeyword.trim()) {
      // 使用搜索接口
      response = await clientApi.searchClients({
        q: searchKeyword.trim(),
        page,
        page_size: itemsPerPage
      })
    } else {
      // 使用列表接口
      response = await clientApi.getClientList({
        page,
        page_size: itemsPerPage
      })
    }
    
    // 处理响应数据，适配不同的响应格式
    const data = response.data || response.list || response.items || []
    const total = response.total || response.count || 0
    
    vendors.value = data.map(apiToUI)
    totalCount.value = total
    currentPage.value = page
  } catch (error) {
    console.error('加载客户列表失败:', error)
    toast.error('加载客户列表失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 搜索输入处理（防抖）
const handleSearchInput = () => {
  if (searchTimer) {
    clearTimeout(searchTimer)
  }
  searchTimer = setTimeout(() => {
    loadClients(1, searchQuery.value)
  }, 500)
}

const filteredVendors = computed(() => {
  // 数据已经由后端分页，直接返回
  return vendors.value
})

const isAllSelected = computed(() => {
  return filteredVendors.value.length > 0 && 
         selectedVendors.value.length === filteredVendors.value.length
})

const totalPages = computed(() => {
  return Math.ceil(totalCount.value / itemsPerPage)
})

const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selectedVendors.value = []
  } else {
    selectedVendors.value = filteredVendors.value.map(v => v.id)
  }
}

const toggleVendor = (id) => {
  const index = selectedVendors.value.indexOf(id)
  if (index > -1) {
    selectedVendors.value.splice(index, 1)
  } else {
    selectedVendors.value.push(id)
  }
}

// 移除 togglePassword 函数，因为不再显示密码

const getPermissionTagClass = (benefitName) => {
  if (!benefitName) return 'tag tag-default'
  // 如果权益名称包含 SVIP 或超级，使用 svip 样式
  if (benefitName.includes('SVIP') || benefitName.includes('超级')) {
    return 'tag tag-svip'
  }
  // 如果权益名称包含 VIP，使用 vip 样式
  if (benefitName.includes('VIP')) {
    return 'tag tag-vip'
  }
  // 其他情况使用默认样式
  return 'tag tag-default'
}

const getStatusTagClass = (status) => {
  return status === '正常' ? 'tag tag-normal' : 'tag tag-disabled'
}

const handleVendorClick = (id) => {
  // 点击厂商ID可以查看详情或执行其他操作
  console.log('查看厂商详情:', id)
  // 这里可以打开详情弹窗或跳转到详情页面
}

const handleEnable = async () => {
  if (selectedVendors.value.length === 0) {
    toast.error('请先选择要启用的客户')
    return
  }
  
  try {
    const promises = selectedVendors.value.map(id => clientApi.enableClient(parseInt(id)))
    await Promise.all(promises)
    toast.success('启用成功')
  selectedVendors.value = []
    await loadClients(currentPage.value, searchQuery.value)
  } catch (error) {
    console.error('启用失败:', error)
    toast.error('启用失败: ' + (error.message || '未知错误'))
  }
}

const handleDisable = async () => {
  if (selectedVendors.value.length === 0) {
    toast.error('请先选择要禁用的客户')
    return
  }
  
  try {
    const promises = selectedVendors.value.map(id => clientApi.disableClient(parseInt(id)))
    await Promise.all(promises)
    toast.success('禁用成功')
    selectedVendors.value = []
    await loadClients(currentPage.value, searchQuery.value)
  } catch (error) {
    console.error('禁用失败:', error)
    toast.error('禁用失败: ' + (error.message || '未知错误'))
  }
}

const handleDelete = async () => {
  if (selectedVendors.value.length === 0) {
    toast.error('请先选择要删除的客户')
    return
  }
  
  if (!confirm('确定要删除选中的客户吗？此操作不可恢复！')) {
    return
  }
  
  try {
    const promises = selectedVendors.value.map(id => clientApi.deleteClient(parseInt(id)))
    await Promise.all(promises)
    toast.success('删除成功')
    selectedVendors.value = []
    await loadClients(currentPage.value, searchQuery.value)
  } catch (error) {
    console.error('删除失败:', error)
    toast.error('删除失败: ' + (error.message || '未知错误'))
  }
}

const handleAddVendor = async (vendorData) => {
  try {
    // 直接使用传入的数据，只包含 client_email、name、password
    const apiData = uiToApiCreate(vendorData)
    
    await clientApi.createClient(apiData)
    toast.success('添加客户成功')
  showAddModal.value = false
    await loadClients(1, searchQuery.value)
  } catch (error) {
    console.error('添加客户失败:', error)
    toast.error('添加客户失败: ' + (error.message || '未知错误'))
  }
}

const handleEditVendor = async (vendor) => {
  try {
    // 获取客户详情以确保数据最新
    const detail = await clientApi.getClientDetail(parseInt(vendor.id))
    editingVendor.value = apiToUI(detail)
    showEditModal.value = true
  } catch (error) {
    console.error('获取客户详情失败:', error)
    // 如果获取详情失败，使用列表中的数据
  editingVendor.value = { ...vendor }
  showEditModal.value = true
    toast.error('获取客户详情失败，使用列表数据')
  }
}

const handleUpdateVendor = async (vendorData) => {
  try {
    const clientId = parseInt(vendorData.id)
    const apiData = uiToApiUpdate(vendorData)
    
    await clientApi.updateClient(clientId, apiData)
    toast.success('更新客户成功')
    showEditModal.value = false
    editingVendor.value = null
    await loadClients(currentPage.value, searchQuery.value)
  } catch (error) {
    console.error('更新客户失败:', error)
    toast.error('更新客户失败: ' + (error.message || '未知错误'))
  }
}

const goToAuditCenter = () => {
  router.push('/audit-center')
}

// 展开/折叠品牌
const toggleBrands = async (clientId) => {
  const isExpanded = expandedBrands.value[clientId]
  expandedBrands.value[clientId] = !isExpanded
  
  // 如果展开且未加载过品牌数据，则加载
  if (!isExpanded && !brandsData.value[clientId]) {
    await loadBrands(clientId)
  }
}

// 展开/折叠设备类型
const toggleDeviceTypes = async (brandId) => {
  const isExpanded = expandedDeviceTypes.value[brandId]
  expandedDeviceTypes.value[brandId] = !isExpanded
  
  // 如果展开且未加载过设备类型数据，则加载
  if (!isExpanded && !deviceTypesData.value[brandId]) {
    await loadDeviceTypes(brandId)
  }
}

// 加载品牌列表
const loadBrands = async (clientId) => {
  loadingBrands.value[clientId] = true
  try {
    const response = await brandApi.getBrandsByClientId(parseInt(clientId))
    // 适配分页响应格式：可能返回 {list: [], meta: {}} 或 {data: []} 或直接是数组
    const brands = response.list || response.data || (Array.isArray(response) ? response : [])
    brandsData.value[clientId] = brands || []
    
    // 更新厂商的品牌数量和设备类型数量
    const vendor = vendors.value.find(v => v.id === clientId)
    if (vendor) {
      vendor.brandCount = brands.length
      // 计算总设备类型数量
      vendor.deviceTypeCount = brands.reduce((sum, brand) => sum + (brand.device_type_count || 0), 0)
    }
  } catch (error) {
    console.error('加载品牌列表失败:', error)
    toast.error('加载品牌列表失败: ' + (error.message || '未知错误'))
    brandsData.value[clientId] = []
  } finally {
    loadingBrands.value[clientId] = false
  }
}

// 加载设备类型列表
const loadDeviceTypes = async (brandId) => {
  loadingDeviceTypes.value[brandId] = true
  try {
    const response = await deviceTypeApi.getDeviceTypesByBrandId(brandId)
    // 适配分页响应格式：可能返回 {list: [], meta: {}} 或 {data: []} 或直接是数组
    let deviceTypes = response.list || response.data || (Array.isArray(response) ? response : [])
    
    // 处理字段名称映射：API 返回 `name`，UI 使用 `device_type_name`
    deviceTypes = deviceTypes.map(item => ({
      ...item,
      device_type_name: item.name || item.device_type_name || '-'
    }))
    
    // 保存原始设备类型数据，用于错误处理
    const originalDeviceTypes = [...deviceTypes]
    
    // 批量加载权益详情
    const benefitPromises = deviceTypes.map(async (deviceType, index) => {
      // 如果存在 client_benefit_id，则加载权益详情
      if (deviceType.client_benefit_id) {
        try {
          const benefitDetail = await benefitApi.getClientBenefitDetail(deviceType.client_benefit_id)
          // 将权益详情合并到设备类型数据中
          // 优先使用设备类型接口返回的 benefit_expire_at 字段
          return {
            ...deviceType,
            benefit: {
              benefit_name: benefitDetail.benefit_name || '-',
              benefit_quota: benefitDetail.benefit_quota || 0,
              benefit_description: benefitDetail.benefit_description || '',
              benefit_price: benefitDetail.benefit_price || 0,
              enabled: benefitDetail.enabled !== undefined ? benefitDetail.enabled : true,
              // 为了兼容现有显示逻辑，添加一些映射字段
              default_benefit_id: deviceType.client_benefit_id,
              benefit_duration_months: 0, // 权益详情中没有时长信息，使用默认值
              benefit_expire_at: deviceType.benefit_expire_at || null, // 使用设备类型接口返回的到期时间
              status: benefitDetail.enabled ? 1 : 0
            }
          }
        } catch (error) {
          console.warn(`加载权益详情失败 (ID: ${deviceType.client_benefit_id}):`, error)
          // 权益详情加载失败时，仍然使用设备类型接口返回的 benefit_expire_at
          return {
            ...deviceType,
            benefit: {
              benefit_expire_at: deviceType.benefit_expire_at || null,
              // 其他字段使用默认值
              benefit_name: '-',
              benefit_quota: 0,
              default_benefit_id: deviceType.client_benefit_id,
              benefit_duration_months: 0,
              status: 0
            }
          }
        }
      } else {
        // 没有权益ID，但可能仍有 benefit_expire_at 字段
        return {
          ...deviceType,
          benefit: deviceType.benefit_expire_at ? {
            benefit_expire_at: deviceType.benefit_expire_at,
            benefit_name: '-',
            benefit_quota: 0,
            default_benefit_id: null,
            benefit_duration_months: 0,
            status: 0
          } : null
        }
      }
    })
    
    // 使用 Promise.allSettled 确保部分失败不影响整体
    const results = await Promise.allSettled(benefitPromises)
    deviceTypes = results.map((result, index) => {
      if (result.status === 'fulfilled') {
        return result.value
      } else {
        console.error('处理设备类型数据失败:', result.reason)
        // 如果 promise 被 rejected（理论上不应该发生，因为内部已处理错误），返回原始设备类型数据
        return {
          ...originalDeviceTypes[index],
          benefit: null
        }
      }
    }).filter(item => item !== null)
    
    deviceTypesData.value[brandId] = deviceTypes || []
  } catch (error) {
    console.error('加载设备类型列表失败:', error)
    toast.error('加载设备类型列表失败: ' + (error.message || '未知错误'))
    deviceTypesData.value[brandId] = []
  } finally {
    loadingDeviceTypes.value[brandId] = false
  }
}

// 获取厂商的品牌列表
const getBrandsForVendor = (clientId) => {
  if (loadingBrands.value[clientId]) {
    return []
  }
  return brandsData.value[clientId] || []
}

// 获取品牌的设备类型列表
const getDeviceTypesForBrand = (brandId) => {
  if (loadingDeviceTypes.value[brandId]) {
    return []
  }
  return deviceTypesData.value[brandId] || []
}

// 切换设备类型选择
const toggleDeviceType = (deviceTypeId) => {
  const index = selectedVendors.value.indexOf(deviceTypeId)
  if (index > -1) {
    selectedVendors.value.splice(index, 1)
  } else {
    selectedVendors.value.push(deviceTypeId)
  }
}

// 工具函数
const truncateText = (text, maxLength) => {
  if (!text) return ''
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

const formatDuration = (months) => {
  if (!months) return '-'
  return `${months}个月`
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const date = new Date(dateStr)
    return date.toISOString().split('T')[0]
  } catch (e) {
    return '-'
  }
}


const mapStatusToText = (status) => {
  return status === 1 ? '正常' : '禁用'
}

// 编辑设备类型
const handleEditDeviceType = (deviceType) => {
  selectedDeviceType.value = deviceType
  // 找到设备类型所属的品牌ID，用于刷新列表
  for (const vendor of vendors.value) {
    const brands = brandsData.value[vendor.id] || []
    for (const brand of brands) {
      const deviceTypes = deviceTypesData.value[brand.id] || []
      if (deviceTypes.some(dt => dt.id === deviceType.id)) {
        selectedDeviceTypeBrandId.value = brand.id
        break
      }
    }
    if (selectedDeviceTypeBrandId.value) break
  }
  showDeviceTypeEditModal.value = true
}

// 显示设备列表
const handleShowDevices = (deviceModelId) => {
  selectedDeviceModelId.value = deviceModelId
  showDeviceListModal.value = true
    }
    
// 设备类型编辑成功回调
const handleDeviceTypeEditSuccess = async () => {
  // 刷新设备类型列表
  if (selectedDeviceTypeBrandId.value) {
    await loadDeviceTypes(selectedDeviceTypeBrandId.value)
  }
  selectedDeviceType.value = null
  selectedDeviceTypeBrandId.value = null
}

// 添加品牌
const handleAddBrand = (clientId) => {
  // 确保 clientId 是数字类型
  selectedClientIdForBrand.value = Number(clientId)
  showAddBrandModal.value = true
}

// 品牌添加成功回调
const handleBrandAddSuccess = async () => {
  // 刷新品牌列表
  if (selectedClientIdForBrand.value) {
    await loadBrands(selectedClientIdForBrand.value)
    // 更新厂商的品牌数量
    const vendor = vendors.value.find(v => v.id === selectedClientIdForBrand.value)
    if (vendor) {
      const brands = brandsData.value[selectedClientIdForBrand.value] || []
      vendor.brandCount = brands.length
    }
  }
  selectedClientIdForBrand.value = null
}

// 添加设备类型
const handleAddDeviceType = (brandId, clientId) => {
  selectedBrandIdForDeviceType.value = brandId
  selectedClientIdForDeviceType.value = clientId
  showAddDeviceTypeModal.value = true
}

// 设备类型添加成功回调
const handleDeviceTypeAddSuccess = async () => {
  // 刷新设备类型列表
  if (selectedBrandIdForDeviceType.value) {
    await loadDeviceTypes(selectedBrandIdForDeviceType.value)
    // 更新品牌的设备类型数量
    for (const vendor of vendors.value) {
      const brands = brandsData.value[vendor.id] || []
      const brand = brands.find(b => b.id === selectedBrandIdForDeviceType.value)
      if (brand) {
        const deviceTypes = deviceTypesData.value[selectedBrandIdForDeviceType.value] || []
        brand.device_type_count = deviceTypes.length
        break
      }
    }
  }
  selectedBrandIdForDeviceType.value = null
  selectedClientIdForDeviceType.value = null
}

// 页面加载时获取数据
onMounted(() => {
  loadClients(1)
})
</script>

<style scoped>
.super-dashboard {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.dashboard-header {
  background: white;
  padding: 20px 32px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.dashboard-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.audit-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  background: #1a73e8;
  color: white;
  border: none;
  cursor: pointer;
  font-size: 14px;
  padding: 8px 16px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.audit-btn:hover {
  background-color: #1557b0;
}

.audit-btn .btn-icon {
  width: 16px;
  height: 16px;
}

.logout-btn {
  background: transparent;
  border: none;
  color: #333;
  cursor: pointer;
  font-size: 14px;
  padding: 8px 16px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.logout-btn:hover {
  background-color: #f1f3f4;
}

.dashboard-content {
  padding: 24px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.toolbar-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.btn-icon {
  width: 16px;
  height: 16px;
  margin-right: 4px;
}

.search-wrapper {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
  max-width: 400px;
}

.search-icon {
  position: absolute;
  left: 12px;
  width: 16px;
  height: 16px;
  color: #9aa0a6;
  pointer-events: none;
}

.search-input {
  width: 100%;
  padding: 10px 12px 10px 40px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
}

.search-input:focus {
  outline: none;
  border-color: #1a73e8;
}

.data-table {
  width: 100%;
  table-layout: fixed;
}

.selected-row {
  background-color: #e8f0fe !important;
}

.vendor-id-text {
  color: #333;
}


.action-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
}

.device-btn {
  background: #1a73e8;
  border: none;
  cursor: pointer;
  padding: 6px 12px;
  border-radius: 4px;
  color: white;
  font-size: 13px;
  transition: all 0.3s;
}

.device-btn:hover {
  background-color: #1557b0;
}

.edit-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #5f6368;
  transition: all 0.3s;
}

.edit-btn:hover {
  background-color: #f1f3f4;
  color: #1a73e8;
}

.edit-btn svg {
  width: 16px;
  height: 16px;
}

.icon-edit {
  display: block;
}

/* 三级列表样式 */
.expandable-cell-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
}

.expandable-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;
  flex: 1;
}

.add-btn {
  padding: 4px 8px;
  background-color: #1a73e8;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.3s;
  white-space: nowrap;
  min-width: 28px;
}

.add-btn:hover {
  background-color: #1557b0;
}

.chevron-icon {
  width: 16px;
  height: 16px;
  color: #666;
  transition: transform 0.3s;
  flex-shrink: 0;
}

.chevron-icon.expanded {
  transform: rotate(90deg);
}

.vendor-row {
  background-color: white;
}

.brand-row {
  background-color: #fafafa;
}

.brand-indent-cell {
  position: relative;
  padding-left: 20px !important;
}

.brand-indent-cell .indent-marker {
  position: absolute;
  left: 8px;
  top: 50%;
  transform: translateY(-50%);
  width: 2px;
  height: 20px;
  background-color: #ddd;
}

.device-type-row {
  background-color: #f5f5f5;
}

.device-type-indent-cell {
  position: relative;
  padding-left: 40px !important;
}

.device-type-indent-cell::before {
  content: '';
  position: absolute;
  left: 8px;
  top: 0;
  width: 2px;
  height: 100%;
  background-color: #ddd;
}

.description-cell {
  max-width: 300px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.table-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #e8eaed;
}

.footer-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.select-all-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  cursor: pointer;
}

.footer-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.total-count {
  font-size: 14px;
  color: #5f6368;
}
</style>

