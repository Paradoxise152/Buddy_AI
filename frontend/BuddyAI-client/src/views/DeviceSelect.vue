<template>
  <div class="device-select-page">
    <h1 class="page-title">选择设备</h1>
    
    <div class="section-header">
      <div class="signal-icon">
        <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" fill="#667eea"/>
        </svg>
      </div>
      <span class="section-title">可用设备</span>
    </div>

    <!-- 无设备状态 -->
    <div v-if="isEmpty" class="empty-state">
      <div class="empty-icon">
        <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z" fill="#ccc"/>
          <path d="M12 10h-2v2H9v-2H7V9h2V7h1v2h2v1z" fill="#ccc"/>
        </svg>
      </div>
      <p class="empty-title">当前无设备可连接</p>
      <p class="empty-subtitle">请确认设备处于配网模式并重新</p>
      <p class="empty-subtitle">搜索</p>
      <button @click="handleRescan" class="btn btn-secondary rescan-btn">
        重新搜索设备
      </button>
    </div>

    <!-- 有设备列表 -->
    <div v-else class="device-list">
      <div
        v-for="device in devices"
        :key="device.id"
        :class="['device-item', { selected: selectedDevice?.id === device.id }]"
        @click="selectDevice(device)"
      >
        <div class="device-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" :fill="selectedDevice?.id === device.id ? '#667eea' : '#ccc'"/>
          </svg>
        </div>
        <div class="device-info">
          <div class="device-name">{{ device.name }}</div>
          <div class="device-signal">信号强度: {{ device.signal }}%</div>
        </div>
        <div v-if="selectedDevice?.id === device.id" class="check-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z" fill="#667eea"/>
          </svg>
        </div>
      </div>
    </div>

    <button
      v-if="!isEmpty && selectedDevice"
      @click="handleConnect"
      class="btn btn-primary connect-btn"
    >
      连接设备
    </button>

    <!-- 设备连接失败对话框 -->
    <ErrorDialog
      v-if="showDeviceError"
      title="连接失败"
      message="无法连接到设备，请确认设备处于配网模式后重试。"
      @close="showDeviceError = false"
      @retry="handleDeviceRetry"
    />
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import ErrorDialog from '../components/ErrorDialog.vue'

const router = useRouter()
const route = useRoute()

const isEmpty = computed(() => route.query.empty === 'true')

const devices = ref([
  { id: 1, name: 'Buddy AI - Living Room', signal: 95 },
  { id: 2, name: 'Buddy AI - Bedroom', signal: 82 },
  { id: 3, name: 'Buddy AI - Kitchen', signal: 78 }
])

const selectedDevice = ref(null)
const showDeviceError = ref(false)

const selectDevice = (device) => {
  selectedDevice.value = device
}

const handleConnect = () => {
  if (selectedDevice.value) {
    // 模拟连接过程，有20%概率失败
    const success = Math.random() > 0.2
    
    if (success) {
      // 连接成功，跳转到WiFi选择页面
      router.push('/wifi-select')
    } else {
      // 连接失败，显示错误
      showDeviceError.value = true
    }
  }
}

const handleDeviceRetry = () => {
  showDeviceError.value = false
  // 重新搜索设备
  router.push('/device-search')
}

const handleRescan = () => {
  router.push('/device-search')
}
</script>

<style scoped>
.device-select-page {
  min-height: 100vh;
  padding: 20px;
  background: #f5f5f5;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #1a1a1a;
  text-align: center;
  margin-bottom: 24px;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  padding: 0 4px;
}

.signal-icon {
  width: 20px;
  height: 20px;
}

.signal-icon svg {
  width: 100%;
  height: 100%;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.device-list {
  background: white;
  border-radius: 16px;
  padding: 8px;
  margin-bottom: 24px;
}

.device-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  border-radius: 12px;
  cursor: pointer;
  transition: background-color 0.2s;
  position: relative;
}

.device-item:not(:last-child) {
  border-bottom: 1px solid #f0f0f0;
}

.device-item.selected {
  background-color: #e8f0fe;
}

.device-icon {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
}

.device-icon svg {
  width: 100%;
  height: 100%;
}

.device-info {
  flex: 1;
}

.device-name {
  font-size: 16px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 4px;
}

.device-signal {
  font-size: 14px;
  color: #666;
}

.check-icon {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
}

.check-icon svg {
  width: 100%;
  height: 100%;
}

.empty-state {
  background: white;
  border-radius: 16px;
  padding: 48px 24px;
  text-align: center;
  margin-bottom: 24px;
}

.empty-icon {
  width: 64px;
  height: 64px;
  margin: 0 auto 24px;
}

.empty-icon svg {
  width: 100%;
  height: 100%;
}

.empty-title {
  font-size: 18px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.empty-subtitle {
  font-size: 14px;
  color: #666;
  margin-bottom: 4px;
}

.rescan-btn {
  margin-top: 24px;
  max-width: 300px;
}

.connect-btn {
  max-width: 100%;
}
</style>

