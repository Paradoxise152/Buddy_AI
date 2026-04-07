<template>
  <div class="network-config-page">
    <div class="config-header">
      <div class="icon-wrapper">
        <div class="wifi-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" fill="white"/>
          </svg>
        </div>
      </div>
      <h1 class="page-title">Buddy AI 配网</h1>
      <p class="page-subtitle">连接您的设备</p>
    </div>

    <div class="prerequisites-card">
      <div class="prerequisite-item">
        <div class="prerequisite-icon wifi-icon-small">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" fill="#667eea"/>
          </svg>
        </div>
        <span class="prerequisite-text">设备处于配网模式</span>
      </div>
      
      <div class="prerequisite-item">
        <div class="prerequisite-icon bluetooth-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M17.71 7.71L12 2h-1v7.59L6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 11 14.41V22h1l5.71-5.71-4.3-4.29 4.3-4.29zM13 3.83l1.88 1.88-1.6 1.6 1.41 1.41 3.02-3.02L12 2h-1v1.83zm1.88 10.46l-1.6 1.6-1.41-1.41-3.02 3.02L12 22h1v-1.83l-1.88-1.88z" fill="#667eea"/>
          </svg>
        </div>
        <span class="prerequisite-text">配网过程中需要打开WiFi、蓝牙和定位功能</span>
      </div>
      
      <div class="prerequisite-item">
        <div class="prerequisite-icon location-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M12 2C8.13 2 5 5.13 5 9c0 5.25 7 13 7 13s7-7.75 7-13c0-3.87-3.13-7-7-7zm0 9.5c-1.38 0-2.5-1.12-2.5-2.5s1.12-2.5 2.5-2.5 2.5 1.12 2.5 2.5-1.12 2.5-2.5 2.5z" fill="#667eea"/>
          </svg>
        </div>
        <span class="prerequisite-text">请确认路由器已开启2.4G/5G WiFi接入点</span>
      </div>
    </div>

    <button @click="handleSearch" class="btn btn-primary search-btn">
      搜索设备
    </button>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'

const router = useRouter()

const handleSearch = () => {
  router.push('/device-search')
}
</script>

<style scoped>
.network-config-page {
  min-height: 100vh;
  padding: 40px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  background: linear-gradient(180deg, #f5f7fa 0%, #ffffff 100%);
}

.config-header {
  text-align: center;
  margin-bottom: 40px;
}

.icon-wrapper {
  margin-bottom: 24px;
}

.wifi-icon {
  width: 80px;
  height: 80px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.wifi-icon svg {
  width: 48px;
  height: 48px;
}

.page-title {
  font-size: 28px;
  font-weight: 700;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.page-subtitle {
  font-size: 16px;
  color: #666;
}

.prerequisites-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  width: 100%;
  max-width: 400px;
  margin-bottom: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.prerequisite-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 20px;
}

.prerequisite-item:last-child {
  margin-bottom: 0;
}

.prerequisite-icon {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
  margin-top: 2px;
}

.prerequisite-icon svg {
  width: 100%;
  height: 100%;
}

.prerequisite-text {
  font-size: 14px;
  color: #333;
  line-height: 1.5;
  flex: 1;
}

.search-btn {
  max-width: 400px;
  margin-top: auto;
  padding: 16px;
  font-size: 16px;
  font-weight: 600;
}
</style>

