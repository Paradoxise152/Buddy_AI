<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content benefit-modal">
      <div class="modal-header">
        <h2 class="modal-title">权益管理</h2>
        <button @click="handleAddBenefit" class="btn btn-primary add-benefit-btn">
          + 添加权益
        </button>
      </div>
      
      <div class="benefit-list" v-if="!showAddForm && !showEditForm">
        <div v-if="loading" class="loading-state">加载中...</div>
        <div v-else-if="benefits.length === 0" class="empty-state">暂无权益数据</div>
        <div v-else class="benefit-items">
          <div
            v-for="benefit in benefits"
            :key="benefit.id"
            class="benefit-item"
          >
            <div class="benefit-info">
              <div class="benefit-header">
                <h3 class="benefit-name">{{ benefit.benefit_name }}</h3>
                <span class="benefit-status" :class="{ enabled: benefit.enabled, disabled: !benefit.enabled }">
                  {{ benefit.enabled ? '启用' : '禁用' }}
                </span>
              </div>
              <p class="benefit-description">{{ benefit.benefit_description || '-' }}</p>
              <div class="benefit-details">
                <span class="detail-item">
                  <span class="detail-label">配额：</span>
                  <span class="detail-value">{{ benefit.benefit_quota }}</span>
                </span>
                <span class="detail-item">
                  <span class="detail-label">价格：</span>
                  <span class="detail-value">¥{{ benefit.benefit_price }}</span>
                </span>
              </div>
            </div>
            <div class="benefit-actions">
              <!-- iOS 风格切换开关 -->
              <label class="ios-toggle-switch">
                <input
                  type="checkbox"
                  :checked="benefit.enabled"
                  @change="handleToggleStatus(benefit)"
                  :disabled="togglingStatus[benefit.id]"
                />
                <span class="ios-toggle-slider"></span>
              </label>
              <button
                @click="handleEditBenefit(benefit)"
                class="action-btn edit-btn"
                title="编辑"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04c.39-.39.39-1.02 0-1.41l-2.34-2.34c-.39-.39-1.02-.39-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z" fill="currentColor"/>
                </svg>
              </button>
              <button
                @click="handleDeleteBenefit(benefit.id)"
                class="action-btn delete-btn"
                title="删除"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z" fill="currentColor"/>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 添加/编辑权益表单 -->
      <div v-if="showAddForm || showEditForm" class="benefit-form-container">
        <h3 class="form-title">{{ showEditForm ? '编辑权益' : '添加权益' }}</h3>
        <form @submit.prevent="handleSave" class="benefit-form">
          <div class="form-group">
            <label class="form-label">权益名称 <span class="required">*</span></label>
            <input
              v-model="formData.benefit_name"
              type="text"
              class="input-field"
              placeholder="请输入权益名称"
              required
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">权益描述 <span class="required">*</span></label>
            <textarea
              v-model="formData.benefit_description"
              class="input-field textarea-field"
              placeholder="请输入权益描述"
              rows="4"
              required
            ></textarea>
          </div>
          
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">权益配额 <span class="required">*</span></label>
              <input
                v-model.number="formData.benefit_quota"
                type="number"
                class="input-field"
                placeholder="请输入权益配额"
                min="0"
                step="1"
                required
              />
              <p class="form-hint">使用次数</p>
            </div>
            
            <div class="form-group">
              <label class="form-label">权益价格 <span class="required">*</span></label>
              <input
                v-model.number="formData.benefit_price"
                type="number"
                class="input-field"
                placeholder="请输入权益价格"
                min="0"
                step="1"
                required
              />
              <p class="form-hint">单位：元</p>
            </div>
          </div>
          
          <div v-if="showEditForm" class="form-group">
            <label class="form-label">启用状态</label>
            <label class="ios-toggle-switch">
              <input
                type="checkbox"
                v-model="formData.enabled"
              />
              <span class="ios-toggle-slider"></span>
            </label>
            <p class="form-hint">是否启用该权益</p>
          </div>
          
          <div class="form-actions">
            <button type="button" @click="handleCancel" class="btn btn-secondary">
              取消
            </button>
            <button type="submit" class="btn btn-primary" :disabled="saving">
              {{ saving ? '保存中...' : (showEditForm ? '保存' : '添加') }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { benefitApi } from '@/api'
import toast from '@/utils/toast'

const emit = defineEmits(['close'])

const benefits = ref([])
const loading = ref(false)
const showAddForm = ref(false)
const showEditForm = ref(false)
const editingBenefit = ref(null)
const saving = ref(false)
const togglingStatus = ref({}) // 记录正在切换状态的权益ID

const formData = ref({
  benefit_name: '',
  benefit_description: '',
  benefit_price: 0,
  benefit_quota: 0,
  enabled: true
})

// 加载权益列表
const loadBenefits = async () => {
  loading.value = true
  try {
    const response = await benefitApi.getClientBenefitList({
      page: 1,
      page_size: 100
    })
    
    // 处理响应数据
    benefits.value = response.list || response.data || response.items || []
  } catch (error) {
    console.error('加载权益列表失败:', error)
    toast.error('加载权益列表失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 添加权益
const handleAddBenefit = () => {
  formData.value = {
    benefit_name: '',
    benefit_description: '',
    benefit_price: 0,
    benefit_quota: 0,
    enabled: true
  }
  showAddForm.value = true
  showEditForm.value = false
}

// 编辑权益
const handleEditBenefit = (benefit) => {
  editingBenefit.value = benefit
  formData.value = {
    benefit_name: benefit.benefit_name || '',
    benefit_description: benefit.benefit_description || '',
    benefit_price: benefit.benefit_price || 0,
    benefit_quota: benefit.benefit_quota || 0,
    enabled: benefit.enabled !== undefined ? benefit.enabled : true
  }
  showEditForm.value = true
  showAddForm.value = false
}

// 删除权益
const handleDeleteBenefit = async (id) => {
  if (!confirm('确定要删除这个权益吗？')) {
    return
  }
  
  try {
    await benefitApi.deleteClientBenefit(id)
    toast.success('删除成功')
    await loadBenefits()
  } catch (error) {
    console.error('删除权益失败:', error)
    toast.error('删除权益失败: ' + (error.message || '未知错误'))
  }
}

// 保存权益（添加或更新）
const handleSave = async () => {
  // 表单验证
  if (!formData.value.benefit_name || !formData.value.benefit_description) {
    toast.error('请填写完整的权益信息')
    return
  }
  
  if (formData.value.benefit_price < 0 || formData.value.benefit_quota < 0) {
    toast.error('价格和配额必须为非负数')
    return
  }
  
  saving.value = true
  try {
    if (showEditForm.value && editingBenefit.value) {
      // 更新权益
      await benefitApi.updateClientBenefit(editingBenefit.value.id, formData.value)
      toast.success('更新成功')
    } else {
      // 创建权益
      await benefitApi.createClientBenefit({
        benefit_name: formData.value.benefit_name,
        benefit_description: formData.value.benefit_description,
        benefit_price: formData.value.benefit_price,
        benefit_quota: formData.value.benefit_quota
      })
      toast.success('添加成功')
    }
    
    // 重置表单并刷新列表
    showAddForm.value = false
    showEditForm.value = false
    editingBenefit.value = null
    await loadBenefits()
  } catch (error) {
    console.error('保存权益失败:', error)
    toast.error('保存权益失败: ' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

// 切换权益启用/禁用状态
const handleToggleStatus = async (benefit) => {
  const benefitId = benefit.id
  const newEnabled = !benefit.enabled
  
  // 设置切换中状态
  togglingStatus.value[benefitId] = true
  
  try {
    await benefitApi.updateClientBenefit(benefitId, {
      enabled: newEnabled
    })
    
    toast.success(newEnabled ? '权益已启用' : '权益已禁用')
    
    // 更新本地状态
    benefit.enabled = newEnabled
  } catch (error) {
    console.error('切换权益状态失败:', error)
    toast.error('切换权益状态失败: ' + (error.message || '未知错误'))
    // 恢复原状态
    benefit.enabled = !newEnabled
  } finally {
    // 清除切换中状态
    togglingStatus.value[benefitId] = false
  }
}

// 取消操作
const handleCancel = () => {
  showAddForm.value = false
  showEditForm.value = false
  editingBenefit.value = null
  formData.value = {
    benefit_name: '',
    benefit_description: '',
    benefit_price: 0,
    benefit_quota: 0,
    enabled: true
  }
}

onMounted(() => {
  loadBenefits()
})
</script>

<style scoped>
.benefit-modal {
  max-width: 800px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e8eaed;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.add-benefit-btn {
  display: flex;
  align-items: center;
  gap: 8px;
}

.benefit-list {
  min-height: 200px;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.benefit-items {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.benefit-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  background: #f9f9f9;
  border-radius: 8px;
  border: 1px solid #e8eaed;
  transition: all 0.3s;
}

.benefit-item:hover {
  background: #f1f3f4;
  border-color: #dadce0;
}

.benefit-info {
  flex: 1;
  min-width: 0;
}

.benefit-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.benefit-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.benefit-status {
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 12px;
  font-weight: 500;
}

.benefit-status.enabled {
  background-color: #e8f5e9;
  color: #2e7d32;
}

.benefit-status.disabled {
  background-color: #ffebee;
  color: #c62828;
}

.benefit-description {
  font-size: 14px;
  color: #666;
  margin: 0 0 12px 0;
  word-break: break-word;
}

.benefit-details {
  display: flex;
  gap: 24px;
  font-size: 14px;
}

.detail-item {
  display: flex;
  align-items: center;
}

.detail-label {
  color: #666;
  margin-right: 4px;
}

.detail-value {
  color: #333;
  font-weight: 500;
}

.benefit-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
  align-items: center;
}

.action-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 8px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
}

.action-btn svg {
  width: 18px;
  height: 18px;
}

.edit-btn {
  color: #5f6368;
}

.edit-btn:hover {
  background-color: #f1f3f4;
  color: #1a73e8;
}

.delete-btn {
  color: #5f6368;
}

.delete-btn:hover {
  background-color: #fce8e6;
  color: #ea4335;
}

.benefit-form-container {
  padding: 20px 0;
}

.form-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
}

.benefit-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.textarea-field {
  resize: vertical;
  min-height: 80px;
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

.form-hint {
  font-size: 12px;
  color: #999;
  margin: 0;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 8px;
}

/* iOS 风格切换开关 */
.ios-toggle-switch {
  position: relative;
  display: inline-block;
  width: 51px;
  height: 31px;
}

.ios-toggle-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.ios-toggle-slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #ccc;
  transition: 0.3s;
  border-radius: 31px;
}

.ios-toggle-slider:before {
  position: absolute;
  content: "";
  height: 27px;
  width: 27px;
  left: 2px;
  bottom: 2px;
  background-color: white;
  transition: 0.3s;
  border-radius: 50%;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.ios-toggle-switch input:checked + .ios-toggle-slider {
  background-color: #34c759;
}

.ios-toggle-switch input:checked + .ios-toggle-slider:before {
  transform: translateX(20px);
}

.ios-toggle-switch input:disabled + .ios-toggle-slider {
  opacity: 0.5;
  cursor: not-allowed;
}

.ios-toggle-switch input:focus + .ios-toggle-slider {
  box-shadow: 0 0 1px #34c759;
}
</style>
