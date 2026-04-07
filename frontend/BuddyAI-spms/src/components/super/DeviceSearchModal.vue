<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content device-search-modal">
      <div class="modal-header">
        <h2 class="modal-title">设备查询</h2>
        <button @click="$emit('close')" class="close-btn">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </button>
      </div>
      
      <div class="search-content">
        <!-- 查询方式选择 -->
        <div class="search-type-selector">
          <label class="radio-label">
            <input
              type="radio"
              v-model="searchType"
              value="mac"
              @change="clearResults"
            />
            <span>MAC地址查询</span>
          </label>
          <label class="radio-label">
            <input
              type="radio"
              v-model="searchType"
              value="sn"
              @change="clearResults"
            />
            <span>SN码查询</span>
          </label>
        </div>
        
        <!-- 查询表单 -->
        <form @submit.prevent="handleSearch" class="search-form">
          <div class="form-group">
            <label class="form-label">
              {{ searchType === 'mac' ? 'MAC地址' : 'SN码' }}
              <span class="required">*</span>
            </label>
            <input
              v-model="searchValue"
              type="text"
              class="input-field"
              :placeholder="searchType === 'mac' ? '请输入MAC地址，例如：00:11:22:33:44:55' : '请输入SN码'"
              required
              @input="clearResults"
            />
          </div>
          
          <div class="form-actions">
            <button type="button" @click="$emit('close')" class="btn btn-secondary">
              取消
            </button>
            <button type="submit" class="btn btn-primary" :disabled="searching || !searchValue.trim()">
              {{ searching ? '查询中...' : '查询' }}
            </button>
          </div>
        </form>
        
        <!-- 查询结果 -->
        <div v-if="device" class="device-result">
          <h3 class="result-title">查询结果</h3>
          <div class="device-info">
            <div class="info-row">
              <span class="info-label">设备ID：</span>
              <span class="info-value device-id">{{ device.id }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">设备名称：</span>
              <span class="info-value">{{ device.name || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">MAC地址：</span>
              <span class="info-value">{{ device.mac_address || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">序列号：</span>
              <span class="info-value">{{ device.sn || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">主板型号：</span>
              <span class="info-value">{{ device.board || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">设备类型ID：</span>
              <span class="info-value">{{ device.device_model_id || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">启用状态：</span>
              <span class="status-badge" :class="{ enabled: device.enabled, disabled: !device.enabled }">
                {{ device.enabled ? '启用' : '禁用' }}
              </span>
            </div>
            <div class="info-row">
              <span class="info-label">激活状态：</span>
              <span class="status-badge" :class="{ activated: device.is_activated, 'not-activated': !device.is_activated }">
                {{ device.is_activated ? '已激活' : '未激活' }}
              </span>
            </div>
            <div class="info-row">
              <span class="info-label">创建时间：</span>
              <span class="info-value">{{ formatDateTime(device.created_at) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">更新时间：</span>
              <span class="info-value">{{ formatDateTime(device.updated_at) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">最后连接时间：</span>
              <span class="info-value">{{ formatDateTime(device.last_connected_at) }}</span>
            </div>
          </div>
          
          <!-- 操作按钮 -->
          <div class="device-actions">
            <button
              @click="handleEnable"
              class="btn btn-secondary"
              :disabled="processing"
            >
              {{ device.enabled ? '禁用' : '启用' }}
            </button>
            <button
              @click="handleActivate"
              class="btn btn-primary"
              :disabled="device.is_activated || processing"
            >
              {{ device.is_activated ? '已激活' : '激活' }}
            </button>
          </div>
        </div>
        
        <!-- 错误提示 -->
        <div v-if="errorMessage" class="error-message">
          {{ errorMessage }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { deviceApi } from '@/api'
import toast from '@/utils/toast'

const emit = defineEmits(['close'])

const searchType = ref('mac')
const searchValue = ref('')
const device = ref(null)
const searching = ref(false)
const processing = ref(false)
const errorMessage = ref('')

// 清除结果
const clearResults = () => {
  device.value = null
  errorMessage.value = ''
}

// 执行查询
const handleSearch = async () => {
  if (!searchValue.value.trim()) {
    toast.error('请输入查询内容')
    return
  }
  
  searching.value = true
  device.value = null
  errorMessage.value = ''
  
  try {
    let response
    if (searchType.value === 'mac') {
      response = await deviceApi.getDeviceByMac(searchValue.value.trim())
    } else {
      response = await deviceApi.getDeviceBySn(searchValue.value.trim())
    }
    
    device.value = response
    toast.success('查询成功')
  } catch (error) {
    console.error('查询设备失败:', error)
    const errorMsg = error.message || '查询失败，请检查输入内容'
    errorMessage.value = errorMsg
    toast.error(errorMsg)
    device.value = null
  } finally {
    searching.value = false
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
</script>

<style scoped>
.device-search-modal {
  max-width: 600px;
  width: 90%;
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

.search-content {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.search-type-selector {
  display: flex;
  gap: 24px;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 14px;
  color: #333;
}

.radio-label input[type="radio"] {
  cursor: pointer;
}

.search-form {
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

.required {
  color: #ea4335;
}

.input-field {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #dadce0;
  border-radius: 4px;
  font-size: 14px;
  transition: border-color 0.3s;
  box-sizing: border-box;
}

.input-field:focus {
  outline: none;
  border-color: #1a73e8;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.btn {
  padding: 10px 24px;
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

.btn-secondary:hover {
  background-color: #e8eaed;
}

.btn-primary {
  background-color: #1a73e8;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #1557b0;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.device-result {
  margin-top: 24px;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  border: 1px solid #e8eaed;
}

.result-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 16px 0;
}

.device-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.info-row {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 14px;
}

.info-label {
  font-weight: 500;
  color: #666;
  min-width: 120px;
}

.info-value {
  color: #333;
  word-break: break-all;
}

.device-id {
  font-family: monospace;
  font-size: 12px;
  color: #1a73e8;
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

.error-message {
  padding: 12px;
  background-color: #ffebee;
  color: #c62828;
  border-radius: 4px;
  font-size: 14px;
  margin-top: 16px;
}

.device-actions {
  display: flex;
  gap: 12px;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #e8eaed;
}

.device-actions .btn {
  flex: 1;
}
</style>
