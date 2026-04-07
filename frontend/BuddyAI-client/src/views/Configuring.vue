<template>
  <div class="configuring-page">
    <div class="configuring-container">
      <div class="loading-icon">
        <div class="spinner-circle"></div>
      </div>
      <h2 class="configuring-title">正在配置设备...</h2>
      <p class="configuring-subtitle">请稍候，这可能需要几秒钟</p>
    </div>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
let configTimer = null

onMounted(() => {
  // 模拟配置过程，3-5秒后跳转到成功页面
  const delay = 3000 + Math.random() * 2000
  configTimer = setTimeout(() => {
    router.push({
      name: 'ConfigSuccess',
      query: {
        device: 'Buddy AI - Living Room',
        network: 'Home WiFi 2.4G'
      }
    })
  }, delay)
})

onUnmounted(() => {
  if (configTimer) {
    clearTimeout(configTimer)
  }
})
</script>

<style scoped>
.configuring-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  padding: 20px;
}

.configuring-container {
  text-align: center;
}

.loading-icon {
  width: 80px;
  height: 80px;
  margin: 0 auto 32px;
  position: relative;
}

.spinner-circle {
  width: 80px;
  height: 80px;
  border: 4px solid #e0e0e0;
  border-top: 4px solid #667eea;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.configuring-title {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.configuring-subtitle {
  font-size: 14px;
  color: #666;
}
</style>

