<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content fail-modal">
      <div class="modal-header">
        <h2 class="modal-title">导入失败设备列表</h2>
        <button @click="$emit('close')" class="close-btn">
          <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
            <path d="M18 6L6 18M6 6l12 12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
        </button>
      </div>
      
      <div class="modal-body">
        <div class="fail-summary">
          <p class="fail-count">共 {{ failedDevices.length }} 个设备导入失败</p>
        </div>
        
        <div class="action-buttons">
          <button @click="handleCopyJSON" class="btn btn-secondary">
            复制 JSON
          </button>
          <button @click="handleExportExcel" class="btn btn-primary">
            导出 Excel
          </button>
        </div>
        
        <div class="fail-list">
          <table class="fail-table">
            <thead>
              <tr>
                <th>序号</th>
                <th>MAC地址</th>
                <th>序列号</th>
                <th>失败原因</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(device, idx) in failedDevices" :key="idx">
                <td>{{ device.index !== undefined ? device.index : idx + 1 }}</td>
                <td>{{ device.mac_address || '-' }}</td>
                <td>{{ device.sn || '-' }}</td>
                <td class="error-cell">{{ device.error || '未知错误' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      
      <div class="modal-footer">
        <button @click="$emit('close')" class="btn btn-primary">
          关闭
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import * as XLSX from 'xlsx'
import toast from '@/utils/toast'

const props = defineProps({
  failedDevices: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close'])

// 复制 JSON 到剪贴板
const handleCopyJSON = async () => {
  try {
    const jsonString = JSON.stringify(props.failedDevices, null, 2)
    await navigator.clipboard.writeText(jsonString)
    toast.success('已复制到剪贴板')
  } catch (error) {
    console.error('复制失败:', error)
    toast.error('复制失败，请手动复制')
  }
}

// 导出为 Excel
const handleExportExcel = () => {
  try {
    // 准备导出数据
    const exportData = props.failedDevices.map(device => ({
      '序号': device.index !== undefined ? device.index : '-',
      'MAC地址': device.mac_address || '-',
      '序列号': device.sn || '-',
      '失败原因': device.error || '未知错误'
    }))
    
    // 创建工作簿
    const worksheet = XLSX.utils.json_to_sheet(exportData)
    const workbook = XLSX.utils.book_new()
    XLSX.utils.book_append_sheet(workbook, worksheet, '导入失败设备')
    
    // 设置列宽
    const colWidths = [
      { wch: 10 }, // 序号
      { wch: 20 }, // MAC地址
      { wch: 20 }, // 序列号
      { wch: 50 }  // 失败原因
    ]
    worksheet['!cols'] = colWidths
    
    // 导出文件
    const fileName = `设备导入失败列表_${new Date().toISOString().split('T')[0]}.xlsx`
    XLSX.writeFile(workbook, fileName)
    
    toast.success('导出成功')
  } catch (error) {
    console.error('导出失败:', error)
    toast.error('导出失败: ' + (error.message || '未知错误'))
  }
}
</script>

<style scoped>
.fail-modal {
  max-width: 900px;
  width: 90%;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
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

.close-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 8px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.2s;
  color: #666;
}

.close-btn:hover {
  background-color: #f1f3f4;
}

.close-btn svg {
  width: 20px;
  height: 20px;
}

.modal-body {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.fail-summary {
  padding: 12px;
  background-color: #fff3cd;
  border: 1px solid #ffc107;
  border-radius: 4px;
}

.fail-count {
  margin: 0;
  font-size: 14px;
  color: #856404;
  font-weight: 500;
}

.action-buttons {
  display: flex;
  gap: 12px;
}

.btn {
  padding: 8px 16px;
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

.btn-primary:hover {
  background-color: #1557b0;
}

.fail-list {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #e8eaed;
  border-radius: 4px;
}

.fail-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}

.fail-table thead {
  background-color: #f5f5f5;
  position: sticky;
  top: 0;
  z-index: 1;
}

.fail-table th {
  padding: 12px;
  text-align: left;
  font-weight: 600;
  color: #333;
  border-bottom: 2px solid #e8eaed;
}

.fail-table td {
  padding: 12px;
  border-bottom: 1px solid #f0f0f0;
  color: #666;
}

.fail-table tbody tr:hover {
  background-color: #f9f9f9;
}

.error-cell {
  color: #c62828;
  max-width: 300px;
  word-break: break-word;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  padding-top: 16px;
  border-top: 1px solid #e8eaed;
  margin-top: 16px;
}
</style>
