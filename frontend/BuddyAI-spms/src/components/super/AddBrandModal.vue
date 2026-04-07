<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <h2 class="modal-title">添加品牌</h2>
      
      <form @submit.prevent="handleSave" class="modal-form">
        <div class="form-group">
          <label class="form-label">品牌名称 <span class="required">*</span></label>
          <input
            v-model="formData.brand_name"
            type="text"
            class="input-field"
            placeholder="请输入品牌名称"
            required
            @input="clearError('brand_name')"
          />
          <p v-if="errors.brand_name" class="error-message">{{ errors.brand_name }}</p>
        </div>
        
        <div class="form-group">
          <label class="form-label">品牌描述 <span class="required">*</span></label>
          <textarea
            v-model="formData.brand_description"
            class="input-field textarea-field"
            placeholder="请输入品牌描述"
            rows="4"
            required
            @input="clearError('brand_description')"
          ></textarea>
          <p v-if="errors.brand_description" class="error-message">{{ errors.brand_description }}</p>
        </div>
        
        <div class="modal-actions">
          <button type="button" @click="$emit('close')" class="btn btn-secondary">
            取消
          </button>
          <button type="submit" class="btn btn-primary" :disabled="submitting">
            {{ submitting ? '提交中...' : '确认添加' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { brandApi } from '@/api'
import toast from '@/utils/toast'

const props = defineProps({
  clientId: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['close', 'success'])

const formData = ref({
  brand_name: '',
  brand_description: ''
})

const errors = ref({
  brand_name: '',
  brand_description: ''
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
  
  if (!formData.value.brand_name.trim()) {
    errors.value.brand_name = '请输入品牌名称'
    isValid = false
  }
  
  if (!formData.value.brand_description.trim()) {
    errors.value.brand_description = '请输入品牌描述'
    isValid = false
  }
  
  return isValid
}

// 提交表单
const handleSave = async () => {
  // 清除之前的错误
  errors.value = {
    brand_name: '',
    brand_description: ''
  }
  
  // 验证表单
  if (!validateForm()) {
    return
  }
  
  submitting.value = true
  try {
    // 确保 client_id 是数字类型
    const clientId = typeof props.clientId === 'string' ? parseInt(props.clientId, 10) : Number(props.clientId)
    
    await brandApi.createBrand({
      client_id: clientId,
      brand_name: formData.value.brand_name.trim(),
      brand_description: formData.value.brand_description.trim()
    })
    
    toast.success('品牌添加成功')
    emit('success')
    emit('close')
  } catch (error) {
    console.error('添加品牌失败:', error)
    toast.error('添加品牌失败: ' + (error.message || '未知错误'))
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
  z-index: 1000;
}

.modal-content {
  background: white;
  border-radius: 8px;
  padding: 24px;
  width: 90%;
  max-width: 500px;
  max-height: 90vh;
  overflow-y: auto;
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

.textarea-field {
  resize: vertical;
  min-height: 100px;
  font-family: inherit;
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
