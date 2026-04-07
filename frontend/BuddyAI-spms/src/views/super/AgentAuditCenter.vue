<template>
  <div class="audit-center">
    <header class="audit-header">
      <button @click="goBack" class="back-btn">← 返回</button>
      <h1 class="audit-title">智能体审核中心</h1>
      <div></div>
    </header>
    
    <div class="audit-content">
      <!-- 筛选区域 -->
      <div class="filter-tabs">
        <button
          v-for="tab in filterTabs"
          :key="tab.value"
          :class="['filter-tab', { active: currentFilter === tab.value }]"
          @click="handleFilterChange(tab.value)"
        >
          {{ tab.label }}
        </button>
      </div>
      
      <!-- 列表区域 -->
      <div class="table-container">
        <div v-if="loading" class="loading-state">
          加载中...
        </div>
        
        <div v-else-if="agents.length === 0" class="empty-state">
          暂无数据
        </div>
        
        <table v-else class="data-table">
          <thead>
            <tr>
              <th>智能体名称</th>
              <th>提交厂商</th>
              <th>提交时间</th>
              <th>版本号</th>
              <th>审核状态</th>
              <th style="width: 120px;">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="agent in agents" :key="agent.id">
              <td>{{ agent.agent_name || '-' }}</td>
              <!-- 优先使用审核列表中返回的 manufacturer.client_name，其次回退到旧字段 -->
              <td>{{ (agent.manufacturer && agent.manufacturer.client_name) || agent.creator_name || '厂商A' }}</td>
              <td>{{ formatDate(agent.created_at) }}</td>
              <td>{{ agent.version || 'v1.0' }}</td>
              <td>
                <span :class="getStatusClass(agent.audit_status)">
                  {{ getStatusText(agent.audit_status) }}
                </span>
              </td>
              <td>
                <button
                  v-if="agent.audit_status === 1"
                  @click="handleAudit(agent)"
                  class="btn btn-primary btn-sm"
                >
                  审核
                </button>
                <button
                  v-else
                  @click="handleViewDetail(agent)"
                  class="btn btn-secondary btn-sm"
                >
                  查看详情
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        
        <!-- 分页 -->
        <div v-if="totalCount > 0" class="pagination-container">
          <span class="total-count">共{{ totalCount }}条</span>
          <div class="pagination">
            <button
              @click="loadList(currentPage - 1)"
              class="pagination-btn"
              :disabled="currentPage === 1 || loading"
            >
              &lt;
            </button>
            <button
              v-for="page in totalPages"
              :key="page"
              @click="loadList(page)"
              :class="['pagination-btn', { active: currentPage === page }]"
              :disabled="loading"
            >
              {{ page }}
            </button>
            <button
              @click="loadList(currentPage + 1)"
              class="pagination-btn"
              :disabled="currentPage === totalPages || loading"
            >
              &gt;
            </button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 审核弹窗 -->
    <AgentAuditModal
      v-if="showAuditModal"
      :agent-id="selectedAgentId"
      @close="closeAuditModal"
      @success="handleAuditSuccess"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { agentApi } from '@/api'
import toast from '@/utils/toast'
import AgentAuditModal from '../../components/super/AgentAuditModal.vue'

const router = useRouter()

const loading = ref(false)
const agents = ref([])
const totalCount = ref(0)
const currentPage = ref(1)
const itemsPerPage = 10
const currentFilter = ref(1) // 默认待审核
const showAuditModal = ref(false)
const selectedAgentId = ref(null)

const filterTabs = [
  { label: '待审核', value: 1 },
  { label: '已通过', value: 2 },
  { label: '已拒绝', value: 3 }
]

const totalPages = computed(() => {
  return Math.ceil(totalCount.value / itemsPerPage)
})

const loadList = async (page = 1) => {
  loading.value = true
  try {
    const response = await agentApi.getAuditList({
      page,
      page_size: itemsPerPage,
      audit_status: currentFilter.value
    })
    
    agents.value = response.list || []
    totalCount.value = response.meta?.total || 0
    currentPage.value = page
  } catch (error) {
    console.error('加载审核列表失败:', error)
    toast.error('加载审核列表失败: ' + (error.message || '未知错误'))
    agents.value = []
  } finally {
    loading.value = false
  }
}

const handleFilterChange = (status) => {
  currentFilter.value = status
  loadList(1)
}

const handleAudit = (agent) => {
  selectedAgentId.value = agent.id
  showAuditModal.value = true
}

const handleViewDetail = (agent) => {
  selectedAgentId.value = agent.id
  showAuditModal.value = true
}

const closeAuditModal = () => {
  showAuditModal.value = false
  selectedAgentId.value = null
}

const handleAuditSuccess = () => {
  closeAuditModal()
  loadList(currentPage.value)
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  try {
    const date = new Date(dateStr)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch (e) {
    return dateStr
  }
}

const getStatusText = (status) => {
  const statusMap = {
    1: '待审核',
    2: '已通过',
    3: '已拒绝'
  }
  return statusMap[status] || '未知'
}

const getStatusClass = (status) => {
  const classMap = {
    1: 'status-tag status-pending',
    2: 'status-tag status-approved',
    3: 'status-tag status-rejected'
  }
  return classMap[status] || 'status-tag'
}

const goBack = () => {
  router.push('/dashboard')
}

onMounted(() => {
  loadList(1)
})
</script>

<style scoped>
.audit-center {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.audit-header {
  background: white;
  padding: 20px 32px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.back-btn {
  background: transparent;
  border: none;
  color: #333;
  cursor: pointer;
  font-size: 14px;
  padding: 8px 16px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.back-btn:hover {
  background-color: #f1f3f4;
}

.audit-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
}

.audit-content {
  padding: 24px;
}

.filter-tabs {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.filter-tab {
  padding: 10px 20px;
  border: 1px solid #dadce0;
  background: white;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.filter-tab:hover {
  background-color: #f8f9fa;
}

.filter-tab.active {
  background-color: #1a73e8;
  color: white;
  border-color: #1a73e8;
}

.table-container {
  background: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
}

.data-table th {
  text-align: left;
  padding: 12px;
  border-bottom: 1px solid #e8eaed;
  font-weight: 600;
  color: #333;
}

.data-table td {
  padding: 12px;
  border-bottom: 1px solid #f1f3f4;
}

.status-tag {
  display: inline-block;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
}

.status-pending {
  background-color: #fff3cd;
  color: #856404;
}

.status-approved {
  background-color: #d4edda;
  color: #155724;
}

.status-rejected {
  background-color: #f8d7da;
  color: #721c24;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
}

.pagination-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #e8eaed;
}

.total-count {
  font-size: 14px;
  color: #5f6368;
}

.pagination {
  display: flex;
  gap: 8px;
}

.pagination-btn {
  padding: 6px 12px;
  border: 1px solid #dadce0;
  background: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.pagination-btn:hover:not(:disabled) {
  background-color: #f8f9fa;
}

.pagination-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.pagination-btn.active {
  background-color: #1a73e8;
  color: white;
  border-color: #1a73e8;
}
</style>
