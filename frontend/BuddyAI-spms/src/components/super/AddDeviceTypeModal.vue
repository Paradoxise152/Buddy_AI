<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content device-type-modal">
      <h2 class="modal-title">添加设备类型</h2>
      
      <div class="modal-body">
        <!-- 设备类型名称 -->
        <div class="form-section">
          <div class="form-group">
            <label class="form-label">设备类型名称 <span class="required">*</span></label>
            <input
              v-model="formData.name"
              type="text"
              class="input-field"
              placeholder="请输入设备类型名称"
              required
              @input="clearError('name')"
            />
            <p v-if="errors.name" class="error-message">{{ errors.name }}</p>
          </div>
          
          <div class="form-group">
            <label class="form-label">权益时长（天） <span class="required">*</span></label>
            <input
              v-model.number="formData.duration"
              type="number"
              class="input-field"
              placeholder="请输入权益时长（天）"
              min="1"
              required
              @input="clearError('duration')"
            />
            <p v-if="errors.duration" class="error-message">{{ errors.duration }}</p>
          </div>
        </div>
        
        <!-- 智能体选择 -->
        <div class="form-section">
          <label class="form-label">选择智能体 <span class="required">*</span></label>
          <div v-if="loadingAgents" class="loading-state">加载智能体列表中...</div>
          <div v-else-if="agents.length === 0" class="empty-state">该厂商暂无智能体数据</div>
          <div v-else class="agent-cards">
            <div
              v-for="agent in agents"
              :key="agent.id"
              :class="['agent-card', { selected: selectedAgentId === agent.id }]"
              @click="selectAgent(agent.id)"
            >
              <h3 class="agent-name">{{ agent.agent_name || agent.id }}</h3>
              <p v-if="agent.system_prompt" class="agent-description">{{ truncateText(agent.system_prompt, 50) }}</p>
              <p v-else class="agent-description">暂无描述</p>
            </div>
          </div>
          <p v-if="errors.agent" class="error-message">{{ errors.agent }}</p>
        </div>
        
        <!-- 权益选择 -->
        <div class="form-section">
          <label class="form-label">选择权益 <span class="required">*</span></label>
          <div v-if="loadingBenefits" class="loading-state">加载权益列表中...</div>
          <div v-else-if="benefits.length === 0" class="empty-state">暂无权益数据</div>
          <div v-else class="benefit-cards">
            <div
              v-for="benefit in benefits"
              :key="benefit.id"
              :class="['benefit-card', { selected: selectedBenefitId === benefit.id }]"
              @click="selectBenefit(benefit.id)"
            >
              <h3 class="benefit-name">{{ benefit.benefit_name }}</h3>
              <p class="benefit-description">{{ benefit.benefit_description || '暂无描述' }}</p>
            </div>
          </div>
          <p v-if="errors.benefit" class="error-message">{{ errors.benefit }}</p>
        </div>
      </div>
      
      <div class="modal-actions">
        <button type="button" @click="$emit('close')" class="btn btn-secondary">
          取消
        </button>
        <button type="button" @click="handleSubmit" class="btn btn-primary" :disabled="submitting">
          {{ submitting ? '提交中...' : '确认添加' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { agentApi, benefitApi, deviceTypeApi } from '@/api'
import toast from '@/utils/toast'

const props = defineProps({
  brandId: {
    type: Number,
    required: true
  },
  clientId: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['close', 'success'])

const agents = ref([])
const benefits = ref([])
const loadingAgents = ref(false)
const loadingBenefits = ref(false)
const selectedAgentId = ref(null)
const selectedBenefitId = ref(null)
const submitting = ref(false)

const formData = ref({
  name: '',
  duration: null
})

const errors = ref({
  name: '',
  duration: '',
  agent: '',
  benefit: ''
})

// 截断文本
const truncateText = (text, maxLength) => {
  if (!text) return ''
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

// 加载智能体列表
const loadAgents = async () => {
  loadingAgents.value = true
  try {
    const response = await agentApi.getAgentsByClientId(props.clientId, {
      page: 1,
      page_size: 100
    })
    
    agents.value = response.list || response.data || []
  } catch (error) {
    console.error('加载智能体列表失败:', error)
    toast.error('加载智能体列表失败: ' + (error.message || '未知错误'))
  } finally {
    loadingAgents.value = false
  }
}

// 加载权益列表
const loadBenefits = async () => {
  loadingBenefits.value = true
  try {
    const response = await benefitApi.getClientBenefitList({
      page: 1,
      page_size: 100
    })
    
    benefits.value = response.list || response.data || []
  } catch (error) {
    console.error('加载权益列表失败:', error)
    toast.error('加载权益列表失败: ' + (error.message || '未知错误'))
  } finally {
    loadingBenefits.value = false
  }
}

// 选择智能体
const selectAgent = (agentId) => {
  selectedAgentId.value = agentId
  clearError('agent')
}

// 选择权益
const selectBenefit = (benefitId) => {
  selectedBenefitId.value = benefitId
  clearError('benefit')
}

// 清除错误
const clearError = (field) => {
  if (errors.value[field]) {
    errors.value[field] = ''
  }
}

// 验证表单
const validateForm = () => {
  let isValid = true
  
  // 验证设备类型名称
  if (!formData.value.name.trim()) {
    errors.value.name = '请输入设备类型名称'
    isValid = false
  }
  
  // 验证权益时长
  if (formData.value.duration === null || formData.value.duration === undefined || formData.value.duration <= 0) {
    errors.value.duration = '请输入有效的权益时长（大于0的天数）'
    isValid = false
  }
  
  // 验证智能体选择
  if (!selectedAgentId.value) {
    errors.value.agent = '请选择智能体'
    isValid = false
  }
  
  // 验证权益选择
  if (!selectedBenefitId.value) {
    errors.value.benefit = '请选择权益'
    isValid = false
  }
  
  return isValid
}

// 提交表单
const handleSubmit = async () => {
  // 清除之前的错误
  errors.value = {
    name: '',
    duration: '',
    agent: '',
    benefit: ''
  }
  
  // 验证表单
  if (!validateForm()) {
    return
  }
  
  submitting.value = true
  try {
    await deviceTypeApi.createDeviceModel({
      brand_id: props.brandId,
      name: formData.value.name.trim(),
      default_agent_id: selectedAgentId.value,
      client_benefit_id: selectedBenefitId.value,
      duration: Number(formData.value.duration)
    })
    
    toast.success('设备类型添加成功')
    emit('success')
    emit('close')
  } catch (error) {
    console.error('添加设备类型失败:', error)
    toast.error('添加设备类型失败: ' + (error.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadAgents()
  loadBenefits()
})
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

.device-type-modal {
  max-width: 800px;
  width: 90%;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0 0 24px 0;
  padding-bottom: 16px;
  border-bottom: 1px solid #e8eaed;
}

.modal-body {
  flex: 1;
  overflow-y: auto;
  padding: 0;
}

.form-section {
  margin-bottom: 32px;
}

.form-section:last-child {
  margin-bottom: 0;
}

.form-group {
  margin-bottom: 20px;
}

.form-group:last-child {
  margin-bottom: 0;
}

.form-label {
  display: block;
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 8px;
}

.required {
  color: #ea4335;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.agent-cards,
.benefit-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
  margin-top: 8px;
}

.agent-card,
.benefit-card {
  padding: 16px;
  border: 2px solid #e8eaed;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
  background: white;
}

.agent-card:hover,
.benefit-card:hover {
  border-color: #1a73e8;
  background-color: #f8f9fa;
}

.agent-card.selected,
.benefit-card.selected {
  border-color: #1a73e8;
  background-color: #e8f0fe;
}

.agent-name,
.benefit-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.agent-description,
.benefit-description {
  font-size: 14px;
  color: #666;
  margin: 0;
  word-break: break-word;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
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
  margin-top: 24px;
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
