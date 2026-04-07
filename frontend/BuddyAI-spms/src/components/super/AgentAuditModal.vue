<template>
  <div class="modal-overlay" @click.self="handleClose">
    <div class="modal-content audit-modal">
      <div class="modal-header">
        <h2 class="modal-title">智能体审核</h2>
        <button @click="handleClose" class="close-btn">×</button>
      </div>
      
      <div class="modal-body" v-if="loading">
        <div class="loading-state">加载中...</div>
      </div>
      
      <div class="modal-body" v-else-if="agentDetail">
        <div class="audit-layout">
          <!-- 左侧：智能体配置信息 -->
          <div class="config-panel">
            <h3 class="panel-title">智能体配置信息 (只读) - 客户端提交提供的数据</h3>
            
            <!-- 基础信息 -->
            <div class="config-section">
              <h4 class="section-title">基础信息</h4>
              <div class="info-row">
                <span class="info-label">提交厂商:</span>
                <!-- 优先使用 manufacturer.client_name，其次回退到旧字段 -->
                <span class="info-value">{{ (agentDetail.manufacturer && agentDetail.manufacturer.client_name) || agentDetail.creator_name || '厂商A' }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">提交时间:</span>
                <span class="info-value">{{ formatDate(agentDetail.created_at) }}</span>
              </div>
              <div class="info-row">
                <span class="info-label">版本号:</span>
                <span class="info-value">{{ agentDetail.version || 'v1.2' }}</span>
              </div>
            </div>
            
            <!-- 世界观设置 -->
            <div class="config-section">
              <h4 class="section-title">世界观设置</h4>
              <div class="worldview-content">
                <div class="avatar-placeholder">
                  <!-- 使用后端返回的头像 URL，需要拼接 COS 前缀 -->
                  <img v-if="getAvatarUrl(agentDetail.avatar_url)" :src="getAvatarUrl(agentDetail.avatar_url)" alt="Avatar" />
                  <div v-else class="avatar-default">头像</div>
                </div>
                <div class="worldview-info">
                  <div class="info-row">
                    <span class="info-label">名称:</span>
                    <span class="info-value">{{ agentDetail.agent_name || '智能助手1' }}</span>
                  </div>
                  <div class="info-row">
                    <span class="info-label">模板:</span>
                    <span class="info-value">{{ agentDetail.template || '通用对话模板' }}</span>
                  </div>
                  <div class="info-row">
                    <span class="info-label">Prompt:</span>
                    <div class="prompt-content">{{ agentDetail.system_prompt || '你是一个热心助人的智能助手,语气温柔,严禁涉及敏感话题....' }}</div>
                  </div>
                </div>
              </div>
            </div>
            
            <!-- 声音配置 -->
            <div class="config-section">
              <h4 class="section-title">声音配置</h4>
              <div class="info-row">
                <span class="info-label">已选声音:</span>
                <span class="info-value">
                  <!-- 优先使用 voice_info.name，其次回退到旧字段 -->
                  {{ (agentDetail.voice_info && agentDetail.voice_info.name) || agentDetail.voice_name || 'Azure女声' }}
                  <button
                    class="play-btn"
                    :class="{ playing: playingAudio, loading: loadingVoiceDetail }"
                    :title="playingAudio ? '停止播放' : '试听'"
                    :disabled="!agentDetail?.voice_info?.id || loadingVoiceDetail"
                    @click="handlePreviewVoice"
                  >
                    <span v-if="loadingVoiceDetail" class="loading-spinner">⏳</span>
                    <span v-else-if="playingAudio">⏸</span>
                    <span v-else>▶</span>
                  </button>
                </span>
              </div>
              <div class="info-row">
                <span class="info-label">声音克隆:</span>
                <span class="info-value">{{ agentDetail.voice_clone || '未使用' }}</span>
              </div>
            </div>
            
            <!-- 表情管理 -->
            <div class="config-section">
              <h4 class="section-title">表情管理</h4>
              <div class="expression-section">
                <div class="expression-item">
                  <span class="info-label">上眼素材总结:</span>
                  <div class="expression-preview">
                    <div class="preview-placeholder">预览1</div>
                    <div class="preview-placeholder">预览2</div>
                    <button class="preview-btn">预览</button>
                  </div>
                </div>
                <div class="expression-item">
                  <span class="info-label">下眼睑:</span>
                  <div class="expression-preview">
                    <div class="preview-placeholder">预览1</div>
                    <div class="preview-placeholder">预览2</div>
                    <button class="preview-btn">预览</button>
                  </div>
                </div>
                <div class="expression-item">
                  <span class="info-label">表情素材对配:</span>
                  <div class="expression-tags">
                    <span class="expression-tag">开心</span>
                    <span class="expression-tag">悲伤</span>
                    <button class="preview-btn">预览</button>
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- 右侧：模拟对话测试沙箱和审核操作 -->
          <div class="playground-panel">
            <!-- 模拟对话测试沙箱 -->
            <div class="playground-section">
              <h4 class="section-title">模拟对话测试沙箱 (Playground)</h4>
              <div class="chat-container">
                <div class="chat-messages" ref="chatMessagesRef">
                  <div
                    v-for="(message, index) in chatMessages"
                    :key="index"
                    :class="['chat-message', message.type === 'ai' ? 'ai-message' : 'user-message']"
                  >
                    <span class="message-label">{{ message.type === 'ai' ? 'AI:' : 'User:' }}</span>
                    <span class="message-content">{{ message.content }}</span>
                  </div>
                  <div v-if="isStreaming" class="chat-message ai-message">
                    <span class="message-label">AI:</span>
                    <span class="message-content">{{ streamingContent }}<span class="typing-cursor">|</span></span>
                  </div>
                </div>
                <div class="chat-input-container">
                  <input
                    type="text"
                    class="chat-input"
                    placeholder="输入消息..."
                    v-model="chatInput"
                    @keyup.enter="sendMessage"
                    :disabled="isStreaming"
                  />
                  <button @click="sendMessage" class="send-btn" :disabled="isStreaming || !chatInput.trim()">
                    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                      <path d="M2 21l21-9L2 3v7l15 2-15 2v7z" fill="currentColor"/>
                    </svg>
                  </button>
                </div>
              </div>
            </div>
            
            <!-- 审核操作 -->
            <div class="audit-section">
              <h4 class="section-title">审核操作</h4>
              <div class="audit-form">
                <div class="audit-result">
                  <label class="radio-label">
                    <input
                      type="radio"
                      name="auditResult"
                      value="approve"
                      v-model="auditResult"
                    />
                    <span>通过</span>
                  </label>
                  <label class="radio-label">
                    <input
                      type="radio"
                      name="auditResult"
                      value="reject"
                      v-model="auditResult"
                    />
                    <span>驳回</span>
                  </label>
                </div>
                
                <div class="audit-actions">
                  <button
                    @click="handleSubmit"
                    class="btn btn-primary submit-btn"
                    :disabled="!auditResult || submitting"
                  >
                    {{ submitting ? '提交中...' : '提交审核结果' }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { agentApi, commonApi, voiceApi } from '@/api'
import toast from '@/utils/toast'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['close', 'success'])

const loading = ref(false)
const agentDetail = ref(null)
const auditResult = ref('')
const submitting = ref(false)
const chatInput = ref('')
const chatMessages = ref([])
const isStreaming = ref(false)
const streamingContent = ref('')
const chatMessagesRef = ref(null)
const playingAudio = ref(false)
const audioElement = ref(null)
const loadingVoiceDetail = ref(false)

const loadAgentDetail = async () => {
  loading.value = true
  try {
    const detail = await agentApi.getAgentDetail(props.agentId)
    agentDetail.value = detail
  } catch (error) {
    console.error('加载智能体详情失败:', error)
    toast.error('加载智能体详情失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!auditResult.value) {
    toast.error('请选择审核结果')
    return
  }
  
  submitting.value = true
  try {
    if (auditResult.value === 'approve') {
      await agentApi.approveAgent(props.agentId)
      toast.success('审核通过成功')
    } else {
      await agentApi.rejectAgent(props.agentId)
      toast.success('审核拒绝成功')
    }
    emit('success')
  } catch (error) {
    console.error('提交审核结果失败:', error)
    toast.error('提交审核结果失败: ' + (error.message || '未知错误'))
  } finally {
    submitting.value = false
  }
}

// 滚动到底部
const scrollToBottom = () => {
  nextTick(() => {
    if (chatMessagesRef.value) {
      chatMessagesRef.value.scrollTop = chatMessagesRef.value.scrollHeight
    }
  })
}

const sendMessage = async () => {
  const message = chatInput.value.trim()
  if (!message || isStreaming.value) return
  
  // 添加用户消息
  chatMessages.value.push({
    type: 'user',
    content: message
  })
  
  // 清空输入框
  const userMessage = message
  chatInput.value = ''
  
  // 滚动到底部
  scrollToBottom()
  
  // 开始流式对话
  isStreaming.value = true
  streamingContent.value = ''
  
  try {
    await commonApi.testLLMStream(
      {
        system_prompt: agentDetail.value?.system_prompt || '',
        prompt: userMessage
      },
      {
        onMessage: (content) => {
          // 累积流式内容
          streamingContent.value += content
          scrollToBottom()
        },
        onError: (error) => {
          console.error('流式对话错误:', error)
          toast.error('对话测试失败: ' + (error.message || '未知错误'))
          isStreaming.value = false
          streamingContent.value = ''
        },
        onComplete: () => {
          // 流式完成，将内容添加到消息列表
          if (streamingContent.value) {
            chatMessages.value.push({
              type: 'ai',
              content: streamingContent.value
            })
          }
          isStreaming.value = false
          streamingContent.value = ''
          scrollToBottom()
        }
      }
    )
  } catch (error) {
    console.error('发送消息失败:', error)
    toast.error('发送消息失败: ' + (error.message || '未知错误'))
    isStreaming.value = false
    streamingContent.value = ''
  }
}

// 试听音色
const handlePreviewVoice = async () => {
  // 检查 voice_info 是否存在
  if (!agentDetail.value?.voice_info || !agentDetail.value.voice_info.id) {
    toast.error('该智能体暂无音色信息')
    return
  }
  
  // 如果正在播放，则停止播放
  if (playingAudio.value && audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
    playingAudio.value = false
    return
  }
  
  // 停止之前播放的音频
  if (audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
  }
  
  loadingVoiceDetail.value = true
  try {
    // 加载音色详情
    const voiceDetail = await voiceApi.getVoiceDetail(agentDetail.value.voice_info.id)
    
    // 检查 preview_audio 是否存在
    if (!voiceDetail.preview_audio) {
      toast.error('该音色暂无试听音频')
      return
    }
    
    // 构建完整的音频 URL
    const COS_BASE_URL = 'https://cn-buddy-ai-1325519451.cos.ap-shanghai.myqcloud.com/'
    let audioUrl = voiceDetail.preview_audio
    
    // 如果 preview_audio 不是完整的 URL，则添加前缀
    if (!audioUrl.startsWith('http://') && !audioUrl.startsWith('https://')) {
      // 确保路径以 / 开头
      if (!audioUrl.startsWith('/')) {
        audioUrl = '/' + audioUrl
      }
      audioUrl = COS_BASE_URL + audioUrl.replace(/^\//, '')
    }
    
    // 创建新的音频元素并播放
    const audio = new Audio(audioUrl)
    audioElement.value = audio
    playingAudio.value = true
    
    // 播放结束时的处理
    audio.onended = () => {
      playingAudio.value = false
      audioElement.value = null
    }
    
    // 播放错误处理
    audio.onerror = () => {
      toast.error('音频播放失败，请检查音频文件')
      playingAudio.value = false
      audioElement.value = null
    }
    
    // 开始播放
    audio.play().catch(error => {
      console.error('播放音频失败:', error)
      toast.error('播放音频失败: ' + (error.message || '未知错误'))
      playingAudio.value = false
      audioElement.value = null
    })
  } catch (error) {
    console.error('加载音色详情失败:', error)
    toast.error('加载音色详情失败: ' + (error.message || '未知错误'))
  } finally {
    loadingVoiceDetail.value = false
  }
}

// 获取完整的头像 URL（拼接 COS 前缀）
const getAvatarUrl = (avatarUrl) => {
  if (!avatarUrl) return null
  
  const COS_BASE_URL = 'https://cn-buddy-ai-1325519451.cos.ap-shanghai.myqcloud.com/'
  
  // 如果已经是完整的 URL，直接返回
  if (avatarUrl.startsWith('http://') || avatarUrl.startsWith('https://')) {
    return avatarUrl
  }
  
  // 如果不是完整 URL，添加前缀
  let url = avatarUrl
  if (!url.startsWith('/')) {
    url = '/' + url
  }
  return COS_BASE_URL + url.replace(/^\//, '')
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

const handleClose = () => {
  emit('close')
}

onMounted(() => {
  loadAgentDetail()
})

// 组件卸载时停止音频播放并清理资源
onBeforeUnmount(() => {
  if (audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
  }
  playingAudio.value = false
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

.audit-modal {
  width: 90%;
  max-width: 1400px;
  max-height: 90vh;
  background: white;
  border-radius: 8px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #e8eaed;
}

.modal-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

.close-btn {
  background: transparent;
  border: none;
  font-size: 24px;
  color: #666;
  cursor: pointer;
  padding: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.close-btn:hover {
  background-color: #f1f3f4;
}

.modal-body {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}

.loading-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.audit-layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}

.config-panel,
.playground-panel {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.panel-title {
  font-size: 14px;
  font-weight: 600;
  color: #666;
  margin-bottom: 16px;
}

.config-section {
  background: #f8f9fa;
  padding: 16px;
  border-radius: 6px;
}

.section-title {
  font-size: 14px;
  font-weight: 600;
  color: #333;
  margin-bottom: 12px;
}

.info-row {
  display: flex;
  margin-bottom: 8px;
  align-items: flex-start;
}

.info-label {
  font-size: 14px;
  color: #666;
  min-width: 100px;
  flex-shrink: 0;
}

.info-value {
  font-size: 14px;
  color: #333;
  flex: 1;
}

.worldview-content {
  display: flex;
  gap: 16px;
}

.avatar-placeholder {
  width: 80px;
  height: 80px;
  border-radius: 8px;
  background: #e8eaed;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.avatar-placeholder img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 8px;
}

.avatar-default {
  color: #999;
  font-size: 12px;
}

.worldview-info {
  flex: 1;
}

.prompt-content {
  font-size: 14px;
  color: #333;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.play-btn {
  background: #1a73e8;
  color: white;
  border: none;
  border-radius: 4px;
  padding: 4px 8px;
  font-size: 12px;
  cursor: pointer;
  margin-left: 8px;
  transition: all 0.3s;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 28px;
}

.play-btn:hover:not(:disabled) {
  background: #1557b0;
}

.play-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.play-btn.playing {
  background: #ea4335;
}

.play-btn.playing:hover:not(:disabled) {
  background: #c5221f;
}

.play-btn.loading {
  background: #fbbc04;
  cursor: wait;
}

.loading-spinner {
  display: inline-block;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.expression-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.expression-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.expression-preview {
  display: flex;
  gap: 8px;
  align-items: center;
}

.preview-placeholder {
  width: 60px;
  height: 60px;
  background: #e8eaed;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: #999;
}

.preview-btn {
  padding: 6px 12px;
  border: 1px solid #dadce0;
  background: white;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}

.expression-tags {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}

.expression-tag {
  padding: 4px 12px;
  background: #e8eaed;
  border-radius: 12px;
  font-size: 12px;
  color: #333;
}

.playground-section {
  background: #f8f9fa;
  padding: 16px;
  border-radius: 6px;
}

.chat-container {
  display: flex;
  flex-direction: column;
  height: 300px;
  background: white;
  border-radius: 4px;
  overflow: hidden;
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.chat-message {
  display: flex;
  gap: 8px;
}

.message-label {
  font-weight: 600;
  font-size: 14px;
}

.ai-message .message-label {
  color: #1a73e8;
}

.user-message .message-label {
  color: #34a853;
}

.message-content {
  font-size: 14px;
  color: #333;
  word-break: break-word;
}

.typing-cursor {
  display: inline-block;
  animation: blink 1s infinite;
  margin-left: 2px;
}

@keyframes blink {
  0%, 50% {
    opacity: 1;
  }
  51%, 100% {
    opacity: 0;
  }
}

.chat-input-container {
  display: flex;
  padding: 12px;
  border-top: 1px solid #e8eaed;
  gap: 8px;
}

.chat-input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #dadce0;
  border-radius: 4px;
  font-size: 14px;
}

.send-btn {
  padding: 8px 16px;
  background: #1a73e8;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.send-btn svg {
  width: 16px;
  height: 16px;
}

.audit-section {
  background: #f8f9fa;
  padding: 16px;
  border-radius: 6px;
}

.audit-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.audit-result {
  display: flex;
  gap: 24px;
}

.radio-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  font-size: 14px;
}

.radio-label input[type="radio"] {
  width: 16px;
  height: 16px;
  cursor: pointer;
}

.audit-actions {
  display: flex;
  justify-content: flex-end;
}

.submit-btn {
  padding: 10px 24px;
  font-size: 14px;
}

.submit-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: #1a73e8;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.btn-primary:hover:not(:disabled) {
  background: #1557b0;
}
</style>
