<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content">
      <h2 class="modal-title">{{ isAdd ? '添加智能体' : '编辑智能体' }}</h2>
      
      <form @submit.prevent="handleSave" class="modal-form">
        <div class="form-group">
          <label class="form-label">智能体名称</label>
          <input
            v-model="formData.name"
            type="text"
            class="input-field"
            placeholder="请输入智能体名称"
            required
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">音色类型</label>
          <input
            v-model="formData.voiceType"
            type="text"
            class="input-field"
            placeholder="请输入音色类型"
            required
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">角色介绍</label>
          <textarea
            v-model="formData.roleIntro"
            class="textarea-field"
            placeholder="请输入角色介绍"
            rows="4"
          ></textarea>
        </div>
        
        <div class="modal-actions">
          <button type="button" @click="$emit('close')" class="btn btn-secondary">
            取消
          </button>
          <button type="submit" class="btn btn-primary">
            保存
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  agent: {
    type: Object,
    default: null
  },
  isAdd: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'save'])

const formData = ref({
  name: '',
  voiceType: '',
  roleIntro: ''
})

watch(() => props.agent, (newAgent) => {
  if (newAgent) {
    formData.value = {
      name: newAgent.name || '',
      voiceType: newAgent.voiceType || '',
      roleIntro: newAgent.roleIntro || ''
    }
  } else {
    formData.value = {
      name: '',
      voiceType: '',
      roleIntro: ''
    }
  }
}, { immediate: true })

const handleSave = () => {
  emit('save', { ...formData.value })
}
</script>

<style scoped>
.textarea-field {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  font-family: inherit;
  resize: vertical;
  transition: border-color 0.3s;
}

.textarea-field:focus {
  outline: none;
  border-color: #1a73e8;
}
</style>

