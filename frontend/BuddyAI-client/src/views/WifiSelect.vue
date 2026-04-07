<template>
  <div class="wifi-select-page">
    <h1 class="page-title">选择WiFi网络</h1>
    
    <div class="section-header">
      <div class="wifi-icon-small">
        <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" fill="#667eea"/>
        </svg>
      </div>
      <span class="section-title">可用网络</span>
    </div>

    <div class="wifi-list">
      <div
        v-for="network in networks"
        :key="network.id"
        :class="['wifi-item', { selected: selectedNetwork?.id === network.id }]"
        @click="selectNetwork(network)"
      >
        <div :class="['wifi-icon-box', { selected: selectedNetwork?.id === network.id }]">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" :fill="selectedNetwork?.id === network.id ? 'white' : '#999'"/>
          </svg>
        </div>
        <div class="wifi-info">
          <div class="wifi-name">{{ network.name }}</div>
          <div class="wifi-security">{{ network.security }}</div>
        </div>
        <div v-if="selectedNetwork?.id === network.id" class="check-icon">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z" fill="#667eea"/>
          </svg>
        </div>
      </div>
    </div>

    <button
      v-if="selectedNetwork"
      @click="handleConfirm"
      class="btn btn-primary confirm-btn"
    >
      确定
    </button>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const networks = ref([
  { id: 1, name: 'Home WiFi 5G', security: '安全' },
  { id: 2, name: 'Home WiFi 2.4G', security: '安全' },
  { id: 3, name: 'Guest Network', security: '开放' },
  { id: 4, name: 'Office WiFi', security: '安全' }
])

const selectedNetwork = ref(null)

const selectNetwork = (network) => {
  selectedNetwork.value = network
}

const handleConfirm = () => {
  if (selectedNetwork.value) {
    // 跳转到密码输入页面
    router.push({
      name: 'WifiPassword',
      query: { network: selectedNetwork.value.name }
    })
  }
}
</script>

<style scoped>
.wifi-select-page {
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

.wifi-icon-small {
  width: 20px;
  height: 20px;
}

.wifi-icon-small svg {
  width: 100%;
  height: 100%;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.wifi-list {
  background: white;
  border-radius: 16px;
  padding: 8px;
  margin-bottom: 24px;
}

.wifi-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  border-radius: 12px;
  cursor: pointer;
  transition: background-color 0.2s;
  position: relative;
}

.wifi-item:not(:last-child) {
  border-bottom: 1px solid #f0f0f0;
}

.wifi-item.selected {
  background-color: #e8f0fe;
}

.wifi-icon-box {
  width: 40px;
  height: 40px;
  border-radius: 8px;
  background-color: #f0f0f0;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.wifi-icon-box.selected {
  background-color: #667eea;
}

.wifi-icon-box svg {
  width: 24px;
  height: 24px;
}

.wifi-info {
  flex: 1;
}

.wifi-name {
  font-size: 16px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 4px;
}

.wifi-security {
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

.confirm-btn {
  max-width: 100%;
}
</style>

