<template>
  <div class="device-search-page">
    <div class="searching-container">
      <div class="loading-icon">
        <div class="spinner-circle"></div>
      </div>
      <h2 class="searching-title">正在搜索设备...</h2>
      <p class="searching-subtitle">请稍候</p>
    </div>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
let searchTimer = null

onMounted(() => {
  // 模拟搜索设备，3秒后跳转到设备选择页面
  searchTimer = setTimeout(() => {
    // 模拟搜索结果：有设备或无设备
    const hasDevices = Math.random() > 0.3 // 70%概率有设备
    
    if (hasDevices) {
      router.push('/device-select')
    } else {
      router.push({
        name: 'DeviceSelect',
        query: { empty: 'true' }
      })
    }
  }, 3000)
})

onUnmounted(() => {
  if (searchTimer) {
    clearTimeout(searchTimer)
  }
})
</script>

<style scoped>
.device-search-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  padding: 20px;
}

.searching-container {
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

.searching-title {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.searching-subtitle {
  font-size: 14px;
  color: #666;
}
</style>

