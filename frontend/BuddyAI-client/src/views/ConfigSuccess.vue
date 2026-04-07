<template>
  <div class="config-success-page">
    <div class="success-container">
      <div class="success-icon">
        <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z" fill="white"/>
        </svg>
      </div>
      <h1 class="success-title">配网成功!</h1>
      <p class="success-subtitle">您的设备已成功连接到网络</p>

      <div class="info-card">
        <div class="info-item">
          <span class="info-label">设备名称</span>
          <span class="info-value">{{ deviceName }}</span>
        </div>
        <div class="info-item">
          <span class="info-label">WiFi网络</span>
          <span class="info-value">{{ networkName }}</span>
        </div>
      </div>

      <button @click="handleComplete" class="btn btn-primary complete-btn">
        完成
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'

const router = useRouter()
const route = useRoute()

const deviceName = computed(() => route.query.device || 'Buddy AI - Living Room')
const networkName = computed(() => route.query.network || 'Home WiFi 2.4G')

const handleComplete = () => {
  // 返回首页
  router.push('/network-config')
}
</script>

<style scoped>
.config-success-page {
  min-height: 100vh;
  padding: 40px 20px;
  background: white;
  display: flex;
  align-items: center;
  justify-content: center;
}

.success-container {
  text-align: center;
  max-width: 400px;
  width: 100%;
}

.success-icon {
  width: 100px;
  height: 100px;
  background: linear-gradient(135deg, #48bb78 0%, #38a169 100%);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 32px;
  box-shadow: 0 4px 12px rgba(72, 187, 120, 0.3);
}

.success-icon svg {
  width: 60px;
  height: 60px;
}

.success-title {
  font-size: 28px;
  font-weight: 700;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.success-subtitle {
  font-size: 16px;
  color: #666;
  margin-bottom: 32px;
}

.info-card {
  background: white;
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 32px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  text-align: left;
}

.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
}

.info-item:not(:last-child) {
  border-bottom: 1px solid #f0f0f0;
}

.info-label {
  font-size: 14px;
  color: #666;
}

.info-value {
  font-size: 14px;
  font-weight: 500;
  color: #1a1a1a;
}

.complete-btn {
  max-width: 100%;
  padding: 16px;
  font-size: 16px;
  font-weight: 600;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
</style>

