<template>
  <div class="admin-account-menu" ref="menuRef">
    <div class="account-trigger" @click="toggleMenu">
      <span class="username">{{ username || '管理员' }}</span>
      <svg 
        class="chevron-icon" 
        :class="{ expanded: showMenu }"
        viewBox="0 0 24 24" 
        fill="none" 
        xmlns="http://www.w3.org/2000/svg"
      >
        <path d="M6 9l6 6 6-6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
      </svg>
    </div>
    
    <div v-if="showMenu" class="dropdown-menu">
      <div class="menu-item" @click="handleChangePassword">
        <svg class="menu-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
        <span>修改密码</span>
      </div>
      <div class="menu-divider"></div>
      <div class="menu-item" @click="handleLogout">
        <svg class="menu-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4m7 14l5-5-5-5m5 5H9" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
        <span>退出登录</span>
      </div>
    </div>
    
    <!-- 修改密码弹窗 -->
    <ChangePasswordModal
      v-if="showPasswordModal"
      @close="showPasswordModal = false"
      @success="handlePasswordChangeSuccess"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { getUsername, removeToken } from '@/utils/auth'
import { adminApi } from '@/api'
import toast from '@/utils/toast'
import ChangePasswordModal from './ChangePasswordModal.vue'

const router = useRouter()
const username = ref('')
const showMenu = ref(false)
const showPasswordModal = ref(false)
const menuRef = ref(null)

// 加载用户名
onMounted(() => {
  username.value = getUsername() || '管理员'
})

// 切换菜单显示
const toggleMenu = () => {
  showMenu.value = !showMenu.value
}

// 点击外部关闭菜单
const handleClickOutside = (event) => {
  if (menuRef.value && !menuRef.value.contains(event.target)) {
    showMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})

// 修改密码
const handleChangePassword = () => {
  showMenu.value = false
  showPasswordModal.value = true
}

// 密码修改成功
const handlePasswordChangeSuccess = () => {
  showPasswordModal.value = false
  toast.success('密码修改成功，请重新登录')
  // 延迟跳转，让用户看到成功提示
  setTimeout(() => {
    handleLogout()
  }, 1500)
}

// 退出登录
const handleLogout = async () => {
  try {
    await adminApi.logout()
  } catch (error) {
    console.error('登出失败:', error)
  } finally {
    removeToken()
    router.push('/login')
  }
}
</script>

<style scoped>
.admin-account-menu {
  position: relative;
}

.account-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  background-color: #f1f3f4;
  border-radius: 20px;
  cursor: pointer;
  transition: all 0.3s;
  user-select: none;
}

.account-trigger:hover {
  background-color: #e8eaed;
}

.username {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.chevron-icon {
  width: 16px;
  height: 16px;
  color: #666;
  transition: transform 0.3s;
}

.chevron-icon.expanded {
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

.menu-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  cursor: pointer;
  transition: background-color 0.2s;
  font-size: 14px;
  color: #333;
}

.menu-item:hover {
  background-color: #f5f5f5;
}

.menu-icon {
  width: 18px;
  height: 18px;
  color: #666;
}

.menu-divider {
  height: 1px;
  background-color: #e8eaed;
  margin: 4px 0;
}
</style>
