<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <h2 class="modal-title">{{ isEdit ? '编辑厂商' : '添加新厂商' }}</h2>
      
      <form @submit.prevent="handleSave" class="modal-form">
        <div class="form-group">
          <label class="form-label">联系邮箱</label>
          <input
            v-model="formData.client_email"
            type="email"
            class="input-field"
            placeholder="请输入联系邮箱"
            required
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">厂商名称</label>
          <input
            v-model="formData.name"
            type="text"
            class="input-field"
            placeholder="请输入厂商名称"
            required
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">密码</label>
          <input
            v-model="formData.password"
            type="password"
            class="input-field"
            :placeholder="isEdit ? '留空则不修改密码' : '请输入密码'"
            :required="!isEdit"
          />
        </div>
        
        <div class="modal-actions">
          <button type="button" @click="$emit('close')" class="btn btn-secondary">
            取消
          </button>
          <button type="submit" class="btn btn-primary">
            {{ isEdit ? '保存' : '添加启用' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'

const props = defineProps({
  isEdit: {
    type: Boolean,
    default: false
  },
  vendorData: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'save'])

const formData = ref({
  client_email: '',
  name: '',
  password: ''
})

// 初始化表单数据
const initFormData = () => {
  if (props.isEdit && props.vendorData) {
    // 编辑模式：使用传入的厂商数据
    formData.value = {
      client_email: props.vendorData.client_email || props.vendorData.email || '',
      name: props.vendorData.name || '',
      password: props.vendorData.password || ''
    }
  } else {
    // 添加模式：重置表单
    formData.value = {
      client_email: '',
      name: '',
      password: ''
    }
  }
}

onMounted(() => {
  initFormData()
})

// 监听 vendorData 变化，用于编辑模式
watch(() => props.vendorData, () => {
  if (props.isEdit && props.vendorData) {
    initFormData()
  }
}, { deep: true })

const handleSave = () => {
  // 只传递邮箱、名称、密码三项
  const saveData = {
    client_email: formData.value.client_email,
    name: formData.value.name,
    password: formData.value.password
  }
  emit('save', saveData)
}
</script>

<style scoped>
.modal-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.input-field:disabled {
  background-color: #f5f5f5;
  color: #666;
  cursor: not-allowed;
}
</style>

