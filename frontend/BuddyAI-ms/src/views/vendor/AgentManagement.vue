<template>
  <div class="dashboard-container">
    <header class="dashboard-header">
      <div class="header-left">
        <h1 class="dashboard-title">智能体管理</h1>
        <button @click="goBack" class="btn btn-secondary back-btn">
          ← 返回
        </button>
      </div>
      <UserAccount />
    </header>

    <main class="dashboard-main">
      <div class="toolbar">
        <button @click="handleCreateAgent" class="btn btn-primary">
          + 添加智能体
        </button>
      </div>

      <div v-if="loading" class="loading-state">
        加载中...
      </div>

      <div v-else-if="agents.length === 0" class="empty-state">
        暂无智能体数据
      </div>

      <div v-else class="agents-grid">
        <div
          v-for="agent in paginatedAgents"
          :key="agent.id"
          class="agent-card"
          @click="handleEditAgent(agent)"
        >
          <!-- 状态标签 -->
          <div
            v-if="agent.audit_status"
            :class="['audit-status-badge', `status-${agent.audit_status}`]"
          >
            {{ getAuditStatusText(agent.audit_status) }}
          </div>
          <div class="agent-avatar">
            <img
              v-if="getAvatarUrl(agent.avatar_url)"
              :src="getAvatarUrl(agent.avatar_url)"
              alt="智能体头像"
              class="avatar-image"
            />
            <div v-else class="avatar-placeholder">
              <span>智</span>
            </div>
          </div>
          <div class="agent-header">
            <h3 class="agent-name">{{ agent.name }}</h3>
            <button
              v-if="agent.canDelete"
              @click.stop="handleDeleteAgent(agent.id)"
              class="delete-btn"
              title="删除"
            >
              🗑️
            </button>
          </div>
          <p class="agent-subtitle">智能助手</p>
          <p v-if="agent.description" class="agent-description">{{ agent.description }}</p>
          <div class="agent-attributes">
            <p class="agent-attribute">
              <span class="attr-label">音色:</span>
              <span class="attr-value">{{ agent.voice }}</span>
            </p>
            <p class="agent-attribute">
              <span class="attr-label">表情:</span>
              <span class="attr-value configured">已配置</span>
            </p>
          </div>
        </div>
      </div>

      <div v-if="totalCount > 0" class="pagination-container">
        <span class="total-count">共{{ totalCount }}个智能体</span>
        <div class="pagination">
          <button
            @click="loadAgents(currentPage - 1)"
            class="pagination-btn"
            :disabled="currentPage === 1 || loading"
          >
            &lt;
          </button>
          <button
            v-for="page in totalPages"
            :key="page"
            @click="loadAgents(page)"
            :class="['pagination-btn', { active: currentPage === page }]"
            :disabled="loading"
          >
            {{ page }}
          </button>
          <button
            @click="loadAgents(currentPage + 1)"
            class="pagination-btn"
            :disabled="currentPage === totalPages || loading"
          >
            &gt;
          </button>
        </div>
      </div>
    </main>

  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { agentApi } from '@/api'
import { hasToken } from '@/utils/auth'
import { success, error } from '@/utils/toast'
import { confirm } from '@/utils/confirm'
import { getAvatarUrl } from '@/utils/avatar'
import UserAccount from '@/components/UserAccount.vue'

const router = useRouter()
const route = useRoute()

const loading = ref(false)
const agents = ref([])
const totalCount = ref(0)
const currentPage = ref(1)
const itemsPerPage = 8

const paginatedAgents = computed(() => {
  // 后端已处理分页，直接返回
  return agents.value
})

const totalPages = computed(() => {
  return Math.ceil(totalCount.value / itemsPerPage)
})

// 获取审核状态文本
const getAuditStatusText = (status) => {
  const statusMap = {
    1: '待审核',
    2: '通过',
    3: '拒绝'
  }
  return statusMap[status] || '未知'
}

// 将 API 数据转换为 UI 显示格式
const apiToUI = (apiData) => {
  return {
    id: apiData.id,
    name: apiData.agent_name || '未命名智能体',
    voice: apiData.tts_voice_id || '-',
    description: apiData.system_prompt || '',
    avatar_url: apiData.avatar_url || null,
    audit_status: apiData.audit_status || null,
    canDelete: true,
    _raw: apiData
  }
}

const loadAgents = async (page = 1) => {
  loading.value = true
  try {
    const response = await agentApi.getAgentList({
      page,
      page_size: itemsPerPage
    })
    
    // API 返回格式: { list: [...], meta: {...} }
    agents.value = (response.list || []).map(apiToUI)
    totalCount.value = response.meta?.total || agents.value.length
    currentPage.value = page
  } catch (error) {
    console.error('加载智能体列表失败:', error)
    error('加载智能体列表失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

const handleEditAgent = (agent) => {
  // 跳转到编辑页面
  router.push(`/vendor/agent/edit/${agent.id}`)
}

const handleDeleteAgent = async (id) => {
  const confirmed = await confirm('确定要删除该智能体吗？')
  if (!confirmed) {
    return
  }
  try {
    await agentApi.deleteAgent(id)
    success('删除成功')
    await loadAgents(currentPage.value)
  } catch (error) {
    console.error('删除智能体失败:', error)
    error('删除失败: ' + (error.message || '未知错误'))
  }
}

const goBack = () => {
  router.push('/vendor/dashboard')
}

const handleCreateAgent = () => {
  router.push('/vendor/agent/create')
}

onMounted(() => {
  if (!hasToken()) {
    router.push('/vendor/login')
    return
  }
  loadAgents(1)
})
</script>

<style scoped>
.dashboard-container {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.dashboard-header {
  background: white;
  padding: 20px 30px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 20px;
}

.dashboard-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.back-btn {
  padding: 8px 16px;
}

.dashboard-main {
  padding: 30px;
  max-width: 1200px;
  margin: 0 auto;
}

.toolbar {
  margin-bottom: 24px;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #999;
  font-size: 16px;
}

.agents-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
  margin-bottom: 30px;
}

@media (max-width: 1200px) {
  .agents-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 768px) {
  .agents-grid {
    grid-template-columns: repeat(1, 1fr);
  }
}

.agent-card {
  background: white;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  flex-direction: column;
  position: relative;
}

.agent-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

.audit-status-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  z-index: 10;
}

.audit-status-badge.status-1 {
  background-color: #fff3cd;
  color: #856404;
}

.audit-status-badge.status-2 {
  background-color: #d4edda;
  color: #155724;
}

.audit-status-badge.status-3 {
  background-color: #f8d7da;
  color: #721c24;
}

.agent-avatar {
  margin-bottom: 16px;
}

.avatar-placeholder {
  width: 64px;
  height: 64px;
  border-radius: 8px;
  background-color: #f1f3f4;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  color: #666;
  font-weight: 600;
}

.avatar-image {
  width: 64px;
  height: 64px;
  border-radius: 8px;
  object-fit: cover;
}

.agent-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.agent-name {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
  flex: 1;
}

.delete-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 18px;
  padding: 4px;
  opacity: 0.7;
  transition: opacity 0.3s;
}

.delete-btn:hover {
  opacity: 1;
}

.agent-subtitle {
  font-size: 14px;
  color: #999;
  margin: 0 0 12px 0;
}

.agent-description {
  font-size: 14px;
  color: #666;
  margin: 0 0 16px 0;
  line-height: 1.6;
  flex: 1;
}

.agent-attributes {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: auto;
}

.agent-attribute {
  font-size: 13px;
  margin: 0;
  display: flex;
  align-items: center;
}

.attr-label {
  color: #666;
  margin-right: 8px;
}

.attr-value {
  color: #333;
}

.attr-value.configured {
  color: #4caf50;
}

.pagination-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 30px;
}

.total-count {
  font-size: 14px;
  color: #666;
}

.pagination {
  display: flex;
  gap: 8px;
}

.pagination-btn {
  width: 32px;
  height: 32px;
  border: 1px solid #dadce0;
  background: white;
  border-radius: 16px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s;
}

.pagination-btn:hover:not(:disabled) {
  background-color: #f1f3f4;
}

.pagination-btn.active {
  background-color: #667eea;
  color: white;
  border-color: #667eea;
}

.pagination-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}


/* 通用按钮样式 */
.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.3s;
}

.btn-primary {
  background-color: #667eea;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background-color: #5568d3;
}

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background-color: #f1f3f4;
  color: #333;
}

.btn-secondary:hover {
  background-color: #e8eaed;
}
</style>
