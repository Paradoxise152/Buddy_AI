<template>
  <div class="login-container">
    <div class="login-card">
      <h1 class="login-title">Buddy AI超级管理系统</h1>
      
      <form @submit.prevent="handleLogin" class="login-form">
        <div class="form-group">
          <label class="form-label">用户名</label>
          <div class="input-wrapper">
            <span class="input-icon">👤</span>
            <input
              v-model="username"
              type="text"
              class="input-field"
              placeholder="请输入用户名"
              required
            />
          </div>
        </div>
        
        <div class="form-group">
          <label class="form-label">密码</label>
          <div class="input-wrapper">
            <span class="input-icon">🔒</span>
            <input
              v-model="password"
              type="password"
              class="input-field"
              placeholder="请输入密码"
              required
            />
          </div>
        </div>
        
        <button type="submit" class="btn btn-primary login-btn" :disabled="loading">
          {{ loading ? '登录中...' : '登录' }}
        </button>
        <p v-if="errorMessage" class="error-message">{{ errorMessage }}</p>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { adminApi } from '@/api'
import { setToken, setUsername, hasToken } from '@/utils/auth'
import toast from '@/utils/toast'

const router = useRouter()
const username = ref('')
const password = ref('')
const loading = ref(false)
const errorMessage = ref('')

// 如果已登录，自动跳转到 dashboard
onMounted(() => {
  if (hasToken()) {
    router.push('/dashboard')
  }
})

const handleLogin = async () => {
  errorMessage.value = ''
  
  if (!username.value || !password.value) {
    errorMessage.value = '请输入用户名和密码'
    return
  }
  
  loading.value = true
  
  try {
    const response = await adminApi.login({
      username: username.value,
      password: password.value
    })
    
    // 保存 token 和用户名
    if (response.token) {
      setToken(response.token)
      // 保存用户名
      if (response.user && response.user.username) {
        setUsername(response.user.username)
      }
      toast.success('登录成功')
      // 登录成功，跳转到 dashboard
  router.push('/dashboard')
    } else {
      const errorMsg = '登录失败：未收到 token'
      errorMessage.value = errorMsg
      toast.error(errorMsg)
    }
  } catch (error) {
    console.error('登录失败:', error)
    const errorMsg = error.message || '登录失败，请检查用户名和密码'
    errorMessage.value = errorMsg
    toast.error(errorMsg)
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background-color: #ffffff;
}

.login-card {
  background-color: #f5f5f5;
  border-radius: 8px;
  padding: 40px;
  width: 100%;
  max-width: 450px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.login-title {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 32px;
  text-align: center;
  color: #333;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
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

.input-wrapper {
  position: relative;
  display: flex;
  align-items: center;
}

.input-icon {
  position: absolute;
  left: 12px;
  font-size: 16px;
  color: #9aa0a6;
}

.input-wrapper .input-field {
  padding-left: 40px;
}

.login-btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  margin-top: 8px;
}

.login-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.error-message {
  color: #ea4335;
  font-size: 14px;
  text-align: center;
  margin-top: 12px;
}
</style>

