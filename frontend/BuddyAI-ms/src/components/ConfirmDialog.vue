<template>
  <Transition name="confirm">
    <div v-if="visible" class="confirm-overlay" @click.self="handleCancel">
      <div class="confirm-modal">
        <div class="confirm-header">
          <h3 class="confirm-title">{{ title }}</h3>
          <button class="confirm-close" @click="handleCancel">×</button>
        </div>
        <div class="confirm-body">
          <p class="confirm-message">{{ message }}</p>
        </div>
        <div class="confirm-actions">
          <button class="btn btn-secondary" @click="handleCancel">取消</button>
          <button class="btn btn-primary" @click="handleConfirm">确定</button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { ref } from 'vue'

const props = defineProps({
  message: {
    type: String,
    required: true
  },
  title: {
    type: String,
    default: '确认'
  }
})

const emit = defineEmits(['confirm', 'cancel'])

const visible = ref(true)

const handleConfirm = () => {
  visible.value = false
  setTimeout(() => {
    emit('confirm')
  }, 300)
}

const handleCancel = () => {
  visible.value = false
  setTimeout(() => {
    emit('cancel')
  }, 300)
}
</script>

<style scoped>
.confirm-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 10000;
}

.confirm-modal {
  background: white;
  border-radius: 12px;
  min-width: 400px;
  max-width: 90%;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.confirm-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #e8eaed;
}

.confirm-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.confirm-close {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  font-size: 24px;
  color: #666;
  cursor: pointer;
  border-radius: 4px;
  transition: background-color 0.3s;
  display: flex;
  align-items: center;
  justify-content: center;
}

.confirm-close:hover {
  background-color: #f1f3f4;
}

.confirm-body {
  padding: 24px;
}

.confirm-message {
  font-size: 14px;
  color: #333;
  margin: 0;
  line-height: 1.6;
}

.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 20px 24px;
  border-top: 1px solid #e8eaed;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  font-size: 14px;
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
  background-color: #667eea;
  color: white;
}

.btn-primary:hover {
  background-color: #5568d3;
}

/* 动画效果 */
.confirm-enter-active,
.confirm-leave-active {
  transition: opacity 0.3s ease;
}

.confirm-enter-active .confirm-modal,
.confirm-leave-active .confirm-modal {
  transition: transform 0.3s ease, opacity 0.3s ease;
}

.confirm-enter-from,
.confirm-leave-to {
  opacity: 0;
}

.confirm-enter-from .confirm-modal,
.confirm-leave-to .confirm-modal {
  transform: scale(0.9);
  opacity: 0;
}
</style>
