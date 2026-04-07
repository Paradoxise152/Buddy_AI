<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content device-edit-modal">
      <h2 class="modal-title">编辑设备类型 - {{ deviceType?.device_type_name || '未知设备' }}</h2>
      
      <div class="modal-body">
        <!-- 权益列表 -->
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
        
        <!-- 充值表单 -->
        <div class="form-section">
          <div class="form-group">
            <label class="form-label">充值金额（元）<span class="required">*</span></label>
            <input
              v-model.number="formData.amount"
              type="number"
              class="input-field"
              placeholder="请输入充值金额（元）"
              min="0"
              step="0.01"
              @input="clearError('amount')"
            />
            <p v-if="errors.amount" class="error-message">{{ errors.amount }}</p>
          </div>
          
          <div class="form-group">
            <label class="form-label">权益时长（天）<span class="required">*</span></label>
            <input
              v-model.number="formData.durationDays"
              type="number"
              class="input-field"
              placeholder="请输入权益时长（天）"
              min="1"
              @input="clearError('durationDays')"
            />
            <p v-if="errors.durationDays" class="error-message">{{ errors.durationDays }}</p>
          </div>
          
          <div class="form-group">
            <label class="form-label">备注</label>
            <textarea
              v-model="formData.remark"
              class="input-field textarea-field"
              placeholder="请输入备注（可选）"
              rows="3"
            ></textarea>
          </div>
        </div>
      </div>
      
      <div class="modal-actions">
        <button type="button" @click="$emit('close')" class="btn btn-secondary">
          取消
        </button>
        <button type="button" @click="handleSubmit" class="btn btn-primary" :disabled="submitting">
          {{ submitting ? '提交中...' : '确认充值' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { benefitApi } from '@/api'
import toast from '@/utils/toast'

const props = defineProps({
  deviceType: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['close', 'success'])

const benefits = ref([])
const loadingBenefits = ref(false)
const selectedBenefitId = ref(null)
const submitting = ref(false)

const formData = ref({
  amount: null,
  durationDays: null,
  remark: ''
})

const errors = ref({
  benefit: '',
  amount: '',
  durationDays: ''
})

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
  
  // 验证权益选择
  if (!selectedBenefitId.value) {
    errors.value.benefit = '请选择权益'
    isValid = false
  }
  
  // 验证充值金额
  if (!formData.value.amount || formData.value.amount <= 0) {
    errors.value.amount = '请输入有效的充值金额（大于0）'
    isValid = false
  }
  
  // 验证权益时长
  if (!formData.value.durationDays || formData.value.durationDays < 1) {
    errors.value.durationDays = '请输入有效的权益时长（至少1天）'
    isValid = false
  }
  
  return isValid
}

// 提交充值
const handleSubmit = async () => {
  // 清除之前的错误
  errors.value = {
    benefit: '',
    amount: '',
    durationDays: ''
  }
  
  // 验证表单
  if (!validateForm()) {
    return
  }
  
  submitting.value = true
  try {
    // 将金额从元转换为分（*100）
    const amountInCents = Math.round(formData.value.amount * 100)
    
    await benefitApi.rechargeDeviceModel({
      amount: amountInCents,
      client_benefit_id: selectedBenefitId.value,
      device_model_id: props.deviceType.id,
      duration_days: formData.value.durationDays,
      remark: formData.value.remark || '',
      transaction_id: '' // 冗余字段，传空字符串
    })
    
    toast.success('充值成功')
    emit('success')
    emit('close')
  } catch (error) {
    console.error('充值失败:', error)
    toast.error('充值失败: ' + (error.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadBenefits()
})
</script>

<style scoped>
.device-edit-modal {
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

.benefit-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
  margin-top: 8px;
}

.benefit-card {
  padding: 16px;
  border: 2px solid #e8eaed;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
  background: white;
}

.benefit-card:hover {
  border-color: #1a73e8;
  background-color: #f8f9fa;
}

.benefit-card.selected {
  border-color: #1a73e8;
  background-color: #e8f0fe;
}

.benefit-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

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

.textarea-field {
  resize: vertical;
  min-height: 80px;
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
