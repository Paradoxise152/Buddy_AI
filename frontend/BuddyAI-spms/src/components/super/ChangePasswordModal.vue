<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <h2 class="modal-title">修改密码</h2>
      
      <form @submit.prevent="handleSubmit" class="modal-form">
        <div class="form-group">
          <label class="form-label">旧密码 <span class="required">*</span></label>
          <input
            v-model="formData.old_password"
            type="password"
            class="input-field"
            placeholder="请输入旧密码"
            required
            @input="clearError('old_password')"
          />
          <p v-if="errors.old_password" class="error-message">{{ errors.old_password }}</p>
        </div>
        
        <div class="form-group">
          <label class="form-label">新密码 <span class="required">*</span></label>
          <input
            v-model="formData.new_password"
            type="password"
            class="input-field"
            placeholder="请输入新密码（至少6位）"
            required
            @input="clearError('new_password')"
          />
          <p v-if="errors.new_password" class="error-message">{{ errors.new_password }}</p>
        </div>
        
        <div class="form-group">
          <label class="form-label">确认新密码 <span class="required">*</span></label>
          <input
            v-model="formData.confirm_password"
            type="password"
            class="input-field"
            placeholder="请再次输入新密码"
            required
            @input="clearError('confirm_password')"
          />
          <p v-if="errors.confirm_password" class="error-message">{{ errors.confirm_password }}</p>
        </div>
        
        <div class="modal-actions">
          <button type="button" @click="$emit('close')" class="btn btn-secondary">
            取消
          </button>
          <button type="submit" class="btn btn-primary" :disabled="submitting">
            {{ submitting ? '提交中...' : '确认修改' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { adminApi } from '@/api'
import toast from '@/utils/toast'

const emit = defineEmits(['close', 'success'])

const formData = ref({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

const errors = ref({
  old_password: '',
  new_password: '',
  confirm_password: ''
})

const submitting = ref(false)

// 清除错误
const clearError = (field) => {
  if (errors.value[field]) {
    errors.value[field] = ''
  }
}

// 验证表单
const validateForm = () => {
  let isValid = true
  
  // 清除之前的错误
  errors.value = {
    old_password: '',
    new_password: '',
    confirm_password: ''
  }
  
  // 验证旧密码
  if (!formData.value.old_password.trim()) {
    errors.value.old_password = '请输入旧密码'
    isValid = false
  }
  
  // 验证新密码
  if (!formData.value.new_password.trim()) {
    errors.value.new_password = '请输入新密码'
    isValid = false
  } else if (formData.value.new_password.length < 6) {
    errors.value.new_password = '新密码至少需要6位'
    isValid = false
  }
  
  // 验证确认密码
  if (!formData.value.confirm_password.trim()) {
    errors.value.confirm_password = '请再次输入新密码'
    isValid = false
  } else if (formData.value.new_password !== formData.value.confirm_password) {
    errors.value.confirm_password = '两次输入的密码不一致'
    isValid = false
  }
  
  // 验证新旧密码不能相同
  if (formData.value.old_password && formData.value.new_password && 
      formData.value.old_password === formData.value.new_password) {
    errors.value.new_password = '新密码不能与旧密码相同'
    isValid = false
  }
  
  return isValid
}

// 提交表单
const handleSubmit = async () => {
  if (!validateForm()) {
    return
  }
  
  submitting.value = true
  try {
    await adminApi.updatePassword({
      old_password: formData.value.old_password,
      new_password: formData.value.new_password
    })
    
    toast.success('密码修改成功')
    emit('success')
  } catch (error) {
    console.error('修改密码失败:', error)
    const errorMsg = error.message || '修改密码失败'
    toast.error(errorMsg)
    
    // 根据错误信息设置相应的错误提示
    if (errorMsg.includes('旧密码') || errorMsg.includes('old password')) {
      errors.value.old_password = errorMsg
    } else if (errorMsg.includes('新密码') || errorMsg.includes('new password')) {
      errors.value.new_password = errorMsg
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 2000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  padding: 24px;
  width: 90%;
  max-width: 450px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.2);
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0 0 24px 0;
  padding-bottom: 16px;
  border-bottom: 1px solid #e8eaed;
}

.modal-form {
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

.required {
  color: #ea4335;
}

.input-field {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #dadce0;
  border-radius: 4px;
  font-size: 14px;
  transition: border-color 0.3s;
  box-sizing: border-box;
}

.input-field:focus {
  outline: none;
  border-color: #1a73e8;
}

.error-message {
  color: #ea4335;
  font-size: 12px;
  margin-top: 4px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 20px;
  border-top: 1px solid #e8eaed;
  margin-top: 8px;
}

.btn {
  padding: 10px 24px;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s;
}

.btn-secondary {
  background-color: #f1f3f4;
  color: #333;
}

.btn-secondary:hover {
  background-color: #e8eaed;
}

.btn-primary {
  background-color: #1a73e8;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #1557b0;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
