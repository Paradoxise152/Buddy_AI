<template>
  <div class="wifi-password-page">
    <div class="password-header">
      <div class="wifi-icon-large">
        <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M1 9l2 2c4.97-4.97 13.03-4.97 18 0l2-2C16.93 2.93 7.07 2.93 1 9zm8 8l3 3 3-3c-1.65-1.66-4.34-1.66-6 0zm-4-4l2 2c2.76-2.76 7.24-2.76 10 0l2-2C15.14 9.14 8.87 9.14 5 13z" fill="white"/>
        </svg>
      </div>
      <h1 class="page-title">连接到WiFi</h1>
      <p class="network-name">{{ networkName }}</p>
    </div>

    <div class="password-card">
      <label class="password-label">WiFi密码</label>
      <div class="password-input-wrapper">
        <input
          v-model="password"
          :type="showPassword ? 'text' : 'password'"
          class="password-input"
          placeholder="请输入WiFi密码"
          @keyup.enter="handleConnect"
        />
        <button
          @click="togglePassword"
          class="password-toggle"
          type="button"
        >
          <svg v-if="showPassword" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M12 4.5C7 4.5 2.73 7.61 1 12c1.73 4.39 6 7.5 11 7.5s9.27-3.11 11-7.5c-1.73-4.39-6-7.5-11-7.5zM12 17c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5zm0-8c-1.66 0-3 1.34-3 3s1.34 3 3 3 3-1.34 3-3-1.34-3-3-3z" fill="#999"/>
          </svg>
          <svg v-else viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M12 7c2.76 0 5 2.24 5 5 0 .65-.13 1.26-.36 1.83l2.92 2.92c1.51-1.26 2.7-2.89 3.43-4.75-1.73-4.39-6-7.5-11-7.5-1.4 0-2.74.25-3.98.7l2.16 2.16C10.74 7.13 11.35 7 12 7zM2 4.27l2.28 2.28.46.46C3.08 8.3 1.78 10.02 1 12c1.73 4.39 6 7.5 11 7.5 1.55 0 3.03-.3 4.38-.84l.42.42L19.73 22 21 20.73 3.27 3 2 4.27zM7.53 9.8l1.55 1.55c-.05.21-.08.43-.08.65 0 1.66 1.34 3 3 3 .22 0 .44-.03.65-.08l1.55 1.55c-.67.33-1.41.53-2.2.53-2.76 0-5-2.24-5-5 0-.79.2-1.53.53-2.2zm4.31-.78l3.15 3.15.02-.16c0-1.66-1.34-3-3-3l-.17.01z" fill="#999"/>
          </svg>
        </button>
      </div>
    </div>

    <button
      @click="handleConnect"
      class="btn btn-primary connect-btn"
      :disabled="!password"
    >
      连接
    </button>

    <!-- 错误对话框 -->
    <ErrorDialog
      v-if="showError"
      :title="errorTitle"
      :message="errorMessage"
      @close="showError = false"
      @retry="handleRetry"
    />
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import ErrorDialog from '../components/ErrorDialog.vue'

const router = useRouter()
const route = useRoute()

const networkName = computed(() => route.query.network || 'WiFi网络')
const password = ref('')
const showPassword = ref(false)
const showError = ref(false)
const errorTitle = ref('连接失败')
const errorMessage = ref('')

const togglePassword = () => {
  showPassword.value = !showPassword.value
}

const handleConnect = () => {
  if (!password.value) {
    return
  }

  // 模拟连接过程，有30%概率失败
  const success = Math.random() > 0.3

  if (success) {
    // 连接成功，跳转到配置页面
    router.push('/configuring')
  } else {
    // 连接失败，显示错误
    errorMessage.value = 'WiFi密码错误或网络连接失败,请检查密码后重试。'
    showError.value = true
  }
}

const handleRetry = () => {
  showError.value = false
  password.value = ''
}
</script>

<style scoped>
.wifi-password-page {
  min-height: 100vh;
  padding: 40px 20px;
  background: white;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.password-header {
  text-align: center;
  margin-bottom: 40px;
}

.wifi-icon-large {
  width: 80px;
  height: 80px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 24px;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.wifi-icon-large svg {
  width: 48px;
  height: 48px;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.network-name {
  font-size: 16px;
  color: #666;
}

.password-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  width: 100%;
  max-width: 400px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin-bottom: 32px;
}

.password-label {
  display: block;
  font-size: 16px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 12px;
}

.password-input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.password-input {
  flex: 1;
  padding: 14px 50px 14px 16px;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  font-size: 16px;
  background-color: #f8f9fa;
  transition: all 0.3s;
}

.password-input:focus {
  outline: none;
  border-color: #667eea;
  background-color: white;
}

.password-toggle {
  position: absolute;
  right: 12px;
  background: none;
  border: none;
  cursor: pointer;
  padding: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.password-toggle svg {
  width: 24px;
  height: 24px;
}

.connect-btn {
  max-width: 400px;
  padding: 16px;
  font-size: 16px;
  font-weight: 600;
}

.connect-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>

