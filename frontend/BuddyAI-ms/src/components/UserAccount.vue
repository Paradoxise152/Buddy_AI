<template>
  <div class="user-account-container">
    <div class="user-account-trigger" @click="toggleDropdown">
      <span class="user-name">{{ displayName }}</span>
      <svg
        :class="['dropdown-icon', { open: showDropdown }]"
        viewBox="0 0 24 24"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
      >
        <path d="M6 9l6 6 6-6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
      </svg>
    </div>

    <div v-if="showDropdown" class="dropdown-menu">
      <div class="dropdown-item" @click="handleChangePassword">
        修改密码
      </div>
      <div class="dropdown-divider"></div>
      <div class="dropdown-item logout-item" @click="handleLogout">
        退出登录
      </div>
    </div>

    <!-- 修改密码模态框 -->
    <div v-if="showPasswordModal" class="modal-overlay" @click.self="closePasswordModal">
      <div class="modal-content">
        <h2 class="modal-title">修改密码</h2>
        <form @submit.prevent="handleSubmitPassword" class="password-form">
          <div class="form-group">
            <label class="form-label">当前密码</label>
            <input
              v-model="passwordForm.old_password"
              type="password"
              class="input-field"
              placeholder="请输入当前密码"
              required
            />
          </div>
          <div class="form-group">
            <label class="form-label">新密码</label>
            <input
              v-model="passwordForm.new_password"
              type="password"
              class="input-field"
              placeholder="请输入新密码（至少6位）"
              required
              minlength="6"
            />
          </div>
          <div class="form-group">
            <label class="form-label">确认新密码</label>
            <input
              v-model="passwordForm.confirm_password"
              type="password"
              class="input-field"
              placeholder="请再次输入新密码"
              required
              minlength="6"
            />
          </div>
          <div v-if="passwordError" class="error-message">{{ passwordError }}</div>
          <div class="modal-actions">
            <button type="button" @click="closePasswordModal" class="btn btn-secondary">
              取消
            </button>
            <button type="submit" class="btn btn-primary" :disabled="submittingPassword">
              {{ submittingPassword ? '提交中...' : '确定' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { clientApi } from '@/api'
import { removeToken, getToken } from '@/utils/auth'
import { success, error } from '@/utils/toast'

const router = useRouter()

const showDropdown = ref(false)
const showPasswordModal = ref(false)
const displayName = ref('用户')
const loadingProfile = ref(false)
const submittingPassword = ref(false)
const passwordError = ref('')

const passwordForm = ref({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

// 从 API 获取用户信息
const loadUserProfile = async () => {
  if (!getToken()) {
    displayName.value = '用户'
    return
  }
  
  loadingProfile.value = true
  try {
    const profile = await clientApi.getClientProfile()
    // 根据 API 返回的数据结构设置用户名
    // 可能的字段名: username, client_username, name
    displayName.value = profile.username || profile.client_username || profile.name || '用户'
  } catch (err) {
    console.error('获取用户信息失败:', err)
    // 如果获取失败，尝试从 token 解析作为后备方案
    displayName.value = parseUsernameFromToken()
  } finally {
    loadingProfile.value = false
  }
}

// 从 token 中解析用户名（作为后备方案）
const parseUsernameFromToken = () => {
  try {
    const token = getToken()
    if (!token) return '用户'
    
    // JWT token 格式: header.payload.signature
    const payload = token.split('.')[1]
    if (!payload) return '用户'
    
    const decoded = JSON.parse(atob(payload))
    // 尝试从 token 中获取用户名
    return decoded.username || decoded.client_username || decoded.name || '用户'
  } catch (e) {
    console.error('解析 token 失败:', e)
    return '用户'
  }
}

// 切换下拉菜单
const toggleDropdown = () => {
  showDropdown.value = !showDropdown.value
}

// 关闭下拉菜单
const closeDropdown = (event) => {
  if (!event.target.closest('.user-account-container')) {
    showDropdown.value = false
  }
}

// 处理修改密码
const handleChangePassword = () => {
  showDropdown.value = false
  showPasswordModal.value = true
  passwordForm.value = {
    old_password: '',
    new_password: '',
    confirm_password: ''
  }
  passwordError.value = ''
}

// 关闭修改密码模态框
const closePasswordModal = () => {
  showPasswordModal.value = false
  passwordForm.value = {
    old_password: '',
    new_password: '',
    confirm_password: ''
  }
  passwordError.value = ''
}

// 提交修改密码
const handleSubmitPassword = async () => {
  passwordError.value = ''
  
  // 验证新密码长度
  if (passwordForm.value.new_password.length < 6) {
    passwordError.value = '新密码至少需要6位字符'
    return
  }
  
  // 验证两次输入的新密码是否一致
  if (passwordForm.value.new_password !== passwordForm.value.confirm_password) {
    passwordError.value = '两次输入的新密码不一致'
    return
  }
  
  submittingPassword.value = true
  
  try {
    await clientApi.updatePassword({
      old_password: passwordForm.value.old_password,
      new_password: passwordForm.value.new_password
    })
    
    success('密码修改成功，请重新登录')
    closePasswordModal()
    
    // 密码修改成功后会自动登出（根据接口描述）
    setTimeout(() => {
      removeToken()
      router.push('/vendor/login')
    }, 1500)
  } catch (err) {
    console.error('修改密码失败:', err)
    passwordError.value = err.message || '修改密码失败，请检查当前密码是否正确'
  } finally {
    submittingPassword.value = false
  }
}

// 处理退出登录
const handleLogout = async () => {
  showDropdown.value = false
  try {
    await clientApi.clientLogout()
  } catch (err) {
    console.error('登出失败:', err)
  } finally {
    removeToken()
    router.push('/vendor/login')
  }
}

// 初始化用户名
onMounted(() => {
  loadUserProfile()
  document.addEventListener('click', closeDropdown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', closeDropdown)
})
</script>

<style scoped>
.user-account-container {
  position: relative;
}

.user-account-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  background-color: #f1f3f4;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.3s;
  user-select: none;
}

.user-account-trigger:hover {
  background-color: #e8eaed;
}

.user-name {
  font-size: 14px;
  color: #333;
  font-weight: 500;
}

.dropdown-icon {
  width: 16px;
  height: 16px;
  color: #666;
  transition: transform 0.3s;
}

.dropdown-icon.open {
  transform: rotate(180deg);
}

.dropdown-menu {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
  min-width: 160px;
  z-index: 1000;
  overflow: hidden;
}

.dropdown-item {
  padding: 12px 16px;
  font-size: 14px;
  color: #333;
  cursor: pointer;
  transition: background-color 0.2s;
}

.dropdown-item:hover {
  background-color: #f5f5f5;
}

.dropdown-item.logout-item {
  color: #ea4335;
}

.dropdown-item.logout-item:hover {
  background-color: #fce8e6;
}

.dropdown-divider {
  height: 1px;
  background-color: #e8eaed;
  margin: 4px 0;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 2000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  padding: 24px;
  min-width: 400px;
  max-width: 90%;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  margin-bottom: 24px;
  color: #333;
}

.password-form {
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

.input-field {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  transition: border-color 0.3s;
}

.input-field:focus {
  outline: none;
  border-color: #667eea;
}

.error-message {
  color: #ea4335;
  font-size: 14px;
  margin-top: -8px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 8px;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-primary {
  background-color: #667eea;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #5568d3;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background-color: #f1f3f4;
  color: #333;
}

.btn-secondary:hover {
  background-color: #e8eaed;
}
</style>