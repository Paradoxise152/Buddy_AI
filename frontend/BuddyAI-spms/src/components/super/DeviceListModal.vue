<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content device-list-modal">
      <div class="modal-header">
        <h2 class="modal-title">设备列表</h2>
        <div class="header-actions">
          <button
            @click="handleImportClick"
            class="btn btn-secondary import-btn"
            :disabled="processing"
            title="批量导入设备"
          >
            <svg class="btn-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M19 9h-4V3H9v6H5l7 7 7-7zM5 18v2h14v-2H5z" fill="currentColor"/>
            </svg>
            批量导入
          </button>
          <button @click="$emit('close')" class="close-btn">
            <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </button>
        </div>
      </div>
      
      <div class="device-list-content">
        <!-- 批量操作工具栏 -->
        <div v-if="!loading && devices.length > 0" class="batch-actions">
          <div class="batch-actions-left">
            <label class="select-all-label">
              <input
                type="checkbox"
                :checked="isAllSelected"
                @change="toggleSelectAll"
              />
              全选
            </label>
            <span class="selected-count">已选择 {{ selectedDevices.length }} 个设备</span>
          </div>
          <div class="batch-actions-right">
            <button
              @click="handleBatchEnable"
              class="btn btn-secondary"
              :disabled="selectedDevices.length === 0 || processing"
            >
              批量启用
            </button>
            <button
              @click="handleBatchDisable"
              class="btn btn-secondary"
              :disabled="selectedDevices.length === 0 || processing"
            >
              批量禁用
            </button>
            <button
              @click="handleBatchActivate"
              class="btn btn-primary"
              :disabled="selectedDevices.length === 0 || processing"
            >
              批量激活
            </button>
          </div>
        </div>
        
        <div v-if="loading" class="loading-state">加载中...</div>
        <div v-else-if="devices.length === 0" class="empty-state">暂无设备数据</div>
        <div v-else>
          <table class="device-table">
            <thead>
              <tr>
                <th style="width: 50px;">
                  <input
                    type="checkbox"
                    :checked="isAllSelected"
                    @change="toggleSelectAll"
                  />
                </th>
                <th style="min-width: 180px;">设备ID</th>
                <th style="min-width: 150px;">设备名称</th>
                <th style="min-width: 150px;">MAC地址</th>
                <th style="min-width: 120px;">序列号</th>
                <th style="min-width: 120px;">主板型号</th>
                <th style="min-width: 100px;">启用状态</th>
                <th style="min-width: 100px;">激活状态</th>
                <th style="min-width: 160px;">最后连接时间</th>
                <th style="min-width: 160px;">创建时间</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="device in devices"
                :key="device.id"
                class="device-row"
                :class="{ 'selected-row': selectedDevices.includes(device.id) }"
              >
                <td>
                  <input
                    type="checkbox"
                    :checked="selectedDevices.includes(device.id)"
                    @change="toggleDevice(device.id)"
                  />
                </td>
                <td class="device-id">{{ device.id }}</td>
                <td>{{ device.name || '-' }}</td>
                <td>{{ device.mac_address || '-' }}</td>
                <td>{{ device.sn || '-' }}</td>
                <td>{{ device.board || '-' }}</td>
                <td>
                  <span class="status-badge" :class="{ enabled: device.enabled, disabled: !device.enabled }">
                    {{ device.enabled ? '启用' : '禁用' }}
                  </span>
                </td>
                <td>
                  <span class="status-badge" :class="{ activated: device.is_activated, 'not-activated': !device.is_activated }">
                    {{ device.is_activated ? '已激活' : '未激活' }}
                  </span>
                </td>
                <td>{{ formatDateTime(device.last_connected_at) }}</td>
                <td>{{ formatDateTime(device.created_at) }}</td>
              </tr>
            </tbody>
          </table>
          
          <!-- 分页 -->
          <div v-if="meta.total > 0" class="pagination">
            <div class="pagination-info">
              共 {{ meta.total }} 条，第 {{ meta.page + 1 }} / {{ totalPages }} 页
            </div>
            <div class="pagination-controls">
              <button
                @click="loadDevices(currentPage - 1)"
                class="pagination-btn"
                :disabled="currentPage === 1 || loading"
              >
                上一页
              </button>
              <button
                @click="loadDevices(currentPage + 1)"
                class="pagination-btn"
                :disabled="currentPage >= totalPages || loading"
              >
                下一页
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 隐藏的文件输入 -->
    <input
      ref="fileInputRef"
      type="file"
      accept=".xlsx,.xls,.csv"
      style="display: none"
      @change="handleFileChange"
    />
    
    <!-- 失败结果展示弹窗 -->
    <DeviceImportFailModal
      v-if="showFailModal"
      :failed-devices="importFailedDevices"
      @close="handleFailModalClose"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { deviceApi } from '@/api'
import toast from '@/utils/toast'
import * as XLSX from 'xlsx'
import DeviceImportFailModal from './DeviceImportFailModal.vue'

const props = defineProps({
  deviceModelId: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['close'])

const selectedDevices = ref([])
const processing = ref(false)
const fileInputRef = ref(null)
const showFailModal = ref(false)
const importFailedDevices = ref([])

const devices = ref([])
const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const meta = ref({
  page: 0,
  page_size: 0,
  total: 0
})

const totalPages = computed(() => {
  return Math.ceil(meta.value.total / pageSize.value)
})

const isAllSelected = computed(() => {
  return devices.value.length > 0 && 
         selectedDevices.value.length === devices.value.length
})

// 切换全选
const toggleSelectAll = () => {
  if (isAllSelected.value) {
    selectedDevices.value = []
  } else {
    selectedDevices.value = devices.value.map(d => d.id)
  }
}

// 切换单个设备选择
const toggleDevice = (deviceId) => {
  const index = selectedDevices.value.indexOf(deviceId)
  if (index > -1) {
    selectedDevices.value.splice(index, 1)
  } else {
    selectedDevices.value.push(deviceId)
  }
}

// 批量启用
const handleBatchEnable = async () => {
  if (selectedDevices.value.length === 0) {
    toast.error('请先选择要启用的设备')
    return
  }
  
  processing.value = true
  try {
    const promises = selectedDevices.value.map(id => deviceApi.enableDevice(id))
    await Promise.all(promises)
    toast.success('批量启用成功')
    selectedDevices.value = []
    await loadDevices(currentPage.value)
  } catch (error) {
    console.error('批量启用失败:', error)
    toast.error('批量启用失败: ' + (error.message || '未知错误'))
  } finally {
    processing.value = false
  }
}

// 批量禁用
const handleBatchDisable = async () => {
  if (selectedDevices.value.length === 0) {
    toast.error('请先选择要禁用的设备')
    return
  }
  
  processing.value = true
  try {
    const promises = selectedDevices.value.map(id => deviceApi.disableDevice(id))
    await Promise.all(promises)
    toast.success('批量禁用成功')
    selectedDevices.value = []
    await loadDevices(currentPage.value)
  } catch (error) {
    console.error('批量禁用失败:', error)
    toast.error('批量禁用失败: ' + (error.message || '未知错误'))
  } finally {
    processing.value = false
  }
}

// 批量激活
const handleBatchActivate = async () => {
  if (selectedDevices.value.length === 0) {
    toast.error('请先选择要激活的设备')
    return
  }
  
  processing.value = true
  try {
    const promises = selectedDevices.value.map(id => deviceApi.activateDevice(id))
    await Promise.all(promises)
    toast.success('批量激活成功')
    selectedDevices.value = []
    await loadDevices(currentPage.value)
  } catch (error) {
    console.error('批量激活失败:', error)
    toast.error('批量激活失败: ' + (error.message || '未知错误'))
  } finally {
    processing.value = false
  }
}

// 加载设备列表
const loadDevices = async (page = 1) => {
  loading.value = true
  // 切换页面时清除选中
  if (page !== currentPage.value) {
    selectedDevices.value = []
  }
  try {
    const response = await deviceApi.getDeviceList({
      page: page - 1, // API 使用从0开始的页码
      page_size: pageSize.value,
      device_model_id: props.deviceModelId
    })
    
    devices.value = response.list || response.data || []
    meta.value = response.meta || {
      page: page - 1,
      page_size: pageSize.value,
      total: devices.value.length
    }
    currentPage.value = page
  } catch (error) {
    console.error('加载设备列表失败:', error)
    toast.error('加载设备列表失败: ' + (error.message || '未知错误'))
    devices.value = []
  } finally {
    loading.value = false
  }
}

// 格式化日期时间
const formatDateTime = (dateTime) => {
  if (!dateTime) return '-'
  try {
    const date = new Date(dateTime)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    })
  } catch (error) {
    return dateTime
  }
}

// 点击导入按钮
const handleImportClick = () => {
  fileInputRef.value?.click()
}

// 处理文件选择
const handleFileChange = async (event) => {
  const file = event.target.files?.[0]
  if (!file) return
  
  // 验证文件类型
  const validTypes = ['.xlsx', '.xls', '.csv']
  const fileExtension = '.' + file.name.split('.').pop().toLowerCase()
  if (!validTypes.includes(fileExtension)) {
    toast.error('不支持的文件格式，请上传 Excel (.xlsx, .xls) 或 CSV 文件')
    event.target.value = '' // 清空文件选择
    return
  }
  
  // 验证文件大小（限制 10MB）
  if (file.size > 10 * 1024 * 1024) {
    toast.error('文件大小不能超过 10MB')
    event.target.value = ''
    return
  }
  
  try {
    processing.value = true
    const devices = await parseFile(file)
    if (devices.length === 0) {
      toast.error('文件中没有有效的设备数据')
      event.target.value = ''
      return
    }
    
    // 调用导入接口
    await importDevices(devices)
  } catch (error) {
    console.error('文件处理失败:', error)
    toast.error('文件处理失败: ' + (error.message || '未知错误'))
  } finally {
    processing.value = false
    event.target.value = '' // 清空文件选择
  }
}

// 解析文件（Excel 或 CSV）
const parseFile = (file) => {
  return new Promise((resolve, reject) => {
    const fileExtension = '.' + file.name.split('.').pop().toLowerCase()
    
    if (fileExtension === '.csv') {
      parseCSV(file, resolve, reject)
    } else {
      parseExcel(file, resolve, reject)
    }
  })
}

// 解析 Excel 文件
const parseExcel = (file, resolve, reject) => {
  const reader = new FileReader()
  reader.onload = (e) => {
    try {
      const data = new Uint8Array(e.target.result)
      const workbook = XLSX.read(data, { type: 'array' })
      
      // 读取第一个工作表
      const firstSheetName = workbook.SheetNames[0]
      const worksheet = workbook.Sheets[firstSheetName]
      
      // 转换为 JSON
      const jsonData = XLSX.utils.sheet_to_json(worksheet, { header: 1 })
      
      if (jsonData.length < 2) {
        reject(new Error('Excel 文件至少需要包含表头和一行数据'))
        return
      }
      
      // 解析数据
      const devices = parseDeviceData(jsonData)
      resolve(devices)
    } catch (error) {
      reject(error)
    }
  }
  reader.onerror = () => reject(new Error('读取文件失败'))
  reader.readAsArrayBuffer(file)
}

// 解析 CSV 文件
const parseCSV = (file, resolve, reject) => {
  const reader = new FileReader()
  reader.onload = (e) => {
    try {
      const text = e.target.result
      const lines = text.split('\n').filter(line => line.trim())
      
      if (lines.length < 2) {
        reject(new Error('CSV 文件至少需要包含表头和一行数据'))
        return
      }
      
      // 解析 CSV（简单实现，处理逗号分隔）
      const rows = lines.map(line => {
        // 处理引号内的逗号
        const result = []
        let current = ''
        let inQuotes = false
        
        for (let i = 0; i < line.length; i++) {
          const char = line[i]
          if (char === '"') {
            inQuotes = !inQuotes
          } else if (char === ',' && !inQuotes) {
            result.push(current.trim())
            current = ''
          } else {
            current += char
          }
        }
        result.push(current.trim())
        return result
      })
      
      const devices = parseDeviceData(rows)
      resolve(devices)
    } catch (error) {
      reject(error)
    }
  }
  reader.onerror = () => reject(new Error('读取文件失败'))
  reader.readAsText(file, 'UTF-8')
}

// 解析设备数据（从表头和数据行）
const parseDeviceData = (rows) => {
  if (rows.length < 2) return []
  
  // 第一行是表头
  const headers = rows[0].map(h => String(h).toLowerCase().trim())
  
  // 字段映射（支持多种表头格式）
  const fieldMap = {
    'board': ['board', '主板', '主板型号'],
    'mac_address': ['mac_address', 'mac', 'mac地址', 'mac 地址'],
    'name': ['name', '名称', '设备名称', '设备名'],
    'sn': ['sn', '序列号', 'serial number', 'serial'],
    'is_activated': ['is_activated', 'activated', '激活', '是否激活']
  }
  
  // 找到每个字段在表头中的索引
  const fieldIndices = {}
  Object.keys(fieldMap).forEach(field => {
    const possibleNames = fieldMap[field]
    for (const name of possibleNames) {
      const index = headers.findIndex(h => h === name || h.includes(name))
      if (index !== -1) {
        fieldIndices[field] = index
        break
      }
    }
  })
  
  // 验证必填字段
  const requiredFields = ['board', 'mac_address', 'name', 'sn']
  const missingFields = requiredFields.filter(field => fieldIndices[field] === undefined)
  if (missingFields.length > 0) {
    throw new Error(`缺少必填字段: ${missingFields.join(', ')}`)
  }
  
  // 解析数据行
  const devices = []
  for (let i = 1; i < rows.length; i++) {
    const row = rows[i]
    if (!row || row.length === 0) continue // 跳过空行
    
    // 检查必填字段是否有值
    const board = String(row[fieldIndices.board] || '').trim()
    const macAddress = String(row[fieldIndices.mac_address] || '').trim()
    const name = String(row[fieldIndices.name] || '').trim()
    const sn = String(row[fieldIndices.sn] || '').trim()
    
    if (!board || !macAddress || !name || !sn) {
      continue // 跳过不完整的数据行
    }
    
    // 解析 is_activated（默认为 false）
    let isActivated = false
    if (fieldIndices.is_activated !== undefined) {
      const activatedValue = String(row[fieldIndices.is_activated] || '').trim().toLowerCase()
      isActivated = activatedValue === 'true' || activatedValue === '1' || activatedValue === '是' || activatedValue === 'yes'
    }
    
    devices.push({
      board,
      device_model_id: props.deviceModelId,
      mac_address: macAddress,
      name,
      sn,
      is_activated: isActivated
    })
  }
  
  return devices
}

// 导入设备
const importDevices = async (devices) => {
  try {
    processing.value = true
    const response = await deviceApi.importDevices(devices)
    
    // 显示结果
    const successCount = response.success_count || 0
    const failedCount = response.failed_count || 0
    
    if (successCount > 0) {
      toast.success(`成功导入 ${successCount} 个设备`)
      // 有成功导入的设备，刷新列表
      await loadDevices(currentPage.value)
    }
    
    if (failedCount > 0) {
      importFailedDevices.value = response.failed || []
      showFailModal.value = true
      toast.warning(`有 ${failedCount} 个设备导入失败，请查看详情`)
    }
  } catch (error) {
    console.error('导入设备失败:', error)
    toast.error('导入设备失败: ' + (error.message || '未知错误'))
  } finally {
    processing.value = false
  }
}

// 关闭失败弹窗时刷新列表（如果有成功导入的设备）
const handleFailModalClose = () => {
  showFailModal.value = false
  // 刷新列表以显示新导入的设备
  loadDevices(currentPage.value)
}

onMounted(() => {
  loadDevices(1)
})
</script>

<style scoped>
.device-list-modal {
  max-width: 1400px;
  width: 95%;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e8eaed;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.import-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
}

.import-btn .btn-icon {
  width: 16px;
  height: 16px;
}

.close-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 8px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.2s;
  color: #666;
}

.close-btn:hover {
  background-color: #f1f3f4;
}

.close-btn svg {
  width: 20px;
  height: 20px;
}

.device-list-content {
  min-height: 200px;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.device-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.device-table thead {
  background-color: #f5f5f5;
}

.device-table th {
  padding: 12px;
  text-align: left;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #e8eaed;
}

.device-table td {
  padding: 12px;
  border-bottom: 1px solid #f0f0f0;
  color: #666;
}

.device-row:hover {
  background-color: #f9f9f9;
}

.device-id {
  font-family: monospace;
  font-size: 12px;
  color: #1a73e8;
  word-break: break-all;
  max-width: 200px;
  display: inline-block;
}

.status-badge {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.enabled {
  background-color: #e8f5e9;
  color: #2e7d32;
}

.status-badge.disabled {
  background-color: #ffebee;
  color: #c62828;
}

.status-badge.activated {
  background-color: #e3f2fd;
  color: #1976d2;
}

.status-badge.not-activated {
  background-color: #fafafa;
  color: #757575;
}

.pagination {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid #e8eaed;
}

.pagination-info {
  font-size: 14px;
  color: #666;
}

.pagination-controls {
  display: flex;
  gap: 8px;
}

.pagination-btn {
  padding: 8px 20px;
  border: 1px solid #dadce0;
  background: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.2s;
  white-space: nowrap;
  min-width: 80px;
}

.pagination-btn:hover:not(:disabled) {
  background-color: #f1f3f4;
  border-color: #bdc1c6;
}

.pagination-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.batch-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background-color: #f5f5f5;
  border-radius: 8px;
  margin-bottom: 16px;
}

.batch-actions-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.select-all-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  cursor: pointer;
}

.selected-count {
  font-size: 14px;
  color: #666;
}

.batch-actions-right {
  display: flex;
  gap: 8px;
}

.btn {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s;
}

.btn-secondary {
  background-color: #f1f3f4;
  color: #333;
}

.btn-secondary:hover:not(:disabled) {
  background-color: #e8eaed;
}

.btn-primary {
  background-color: #1a73e8;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #1557b0;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.selected-row {
  background-color: #e8f0fe !important;
}
</style>
