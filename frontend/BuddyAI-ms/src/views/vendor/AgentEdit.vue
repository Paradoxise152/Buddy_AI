<template>
  <div class="agent-edit-container">
    <!-- 顶部导航栏 -->
    <header class="edit-header">
      <div class="header-left">
        <button @click="goBack" class="btn btn-secondary back-btn">
          ← 返回
        </button>
        <div class="header-title">
          <h1 class="main-title">{{ isCreateMode ? '创建智能体' : '编辑智能体' }}</h1>
          <p class="subtitle">配置角色设定和表情管理</p>
        </div>
      </div>
      <button @click="handleSave" class="btn btn-primary save-btn" :disabled="saving">
        {{ saving ? '保存中...' : '保存' }}
      </button>
    </header>

    <div class="edit-content">
      <!-- 左侧导航 -->
      <aside class="sidebar">
        <nav class="nav-menu">
          <button
            :class="['nav-item', { active: activeTab === 'role' }]"
            @click="activeTab = 'role'"
          >
            角色设定
          </button>
          <button
            :class="['nav-item', { active: activeTab === 'expression' }]"
            @click="activeTab = 'expression'"
          >
            表情管理
          </button>
        </nav>
      </aside>

      <!-- 主内容区 -->
      <main class="main-content">
        <!-- 角色设定 -->
        <div v-if="activeTab === 'role'" class="role-settings">
          <!-- 世界观设置 -->
          <section class="settings-section">
            <div class="section-header">
              <h2 class="section-title">世界观设置</h2>
              <button @click="handleOpenTemplateModal" class="btn btn-secondary template-btn">
                使用模板
              </button>
            </div>

            <div class="worldview-form">
              <!-- 头像上传 -->
              <div class="form-group avatar-group">
                <label class="form-label">头像</label>
                <div class="avatar-upload">
                  <div class="avatar-preview">
                    <img
                      v-if="avatarPreviewUrl"
                      :src="avatarPreviewUrl"
                      alt="头像预览"
                      class="avatar-image"
                    />
                    <div v-else class="avatar-placeholder">
                      <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                        <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                      </svg>
                    </div>
                  </div>
                  <input
                    ref="avatarInput"
                    type="file"
                    accept="image/jpeg,image/png,image/jpg"
                    @change="handleAvatarFileSelect"
                    style="display: none"
                  />
                  <button
                    class="btn btn-secondary upload-btn"
                    @click="triggerAvatarUpload"
                    :disabled="uploadingAvatar"
                  >
                    {{ uploadingAvatar ? '上传中...' : '上传头像' }}
                  </button>
                  <p class="upload-hint">支持 JPG、PNG 格式，最大 2MB</p>
                </div>
              </div>

              <!-- 名称 -->
              <div class="form-group">
                <label class="form-label">名称</label>
                <input
                  v-model="formData.agent_name"
                  type="text"
                  class="input-field"
                  placeholder="请输入智能体名称"
                  required
                />
              </div>

              <!-- Prompt -->
              <div class="form-group">
                <label class="form-label">Prompt</label>
                <textarea
                  v-model="formData.system_prompt"
                  class="input-field textarea-field"
                  placeholder="请输入角色设定Prompt..."
                  rows="8"
                ></textarea>
              </div>
            </div>

            <!-- 声音选择 -->
            <div class="voice-selection">
              <h3 class="voice-title">声音选择</h3>
              <div v-if="loadingVoices" class="loading-voices">加载中...</div>
              <div v-else-if="voices.length === 0" class="no-voices">暂无可用声音</div>
              <div v-else class="voice-selection-container">
                <div class="voice-grid">
                  <button
                    v-for="voice in voices"
                    :key="voice.id"
                    :class="['voice-btn', { active: formData.tts_voice_id === voice.id }]"
                    @click="selectVoice(voice.id)"
                  >
                    <span class="voice-name">{{ voice.name }}</span>
                    <button
                      v-if="voice.preview_audio"
                      class="play-btn"
                      @click.stop="playPreview(voice.preview_audio, voice.id)"
                      :disabled="playingAudioId === voice.id && isPlaying"
                    >
                      <svg v-if="playingAudioId !== voice.id || !isPlaying" class="play-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                        <path d="M8 5v14l11-7z" fill="currentColor"/>
                      </svg>
                      <svg v-else class="pause-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                        <rect x="6" y="4" width="4" height="16" fill="currentColor"/>
                        <rect x="14" y="4" width="4" height="16" fill="currentColor"/>
                      </svg>
                    </button>
                  </button>
                </div>
              </div>
            </div>

            <!-- 声音克隆 -->
            <div class="voice-clone">
              <button class="btn btn-secondary clone-btn" @click="showVoiceCloneModal = true">
                <svg class="mic-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z" fill="currentColor"/>
                  <path d="M19 10v2a7 7 0 0 1-14 0v-2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                  <line x1="12" y1="19" x2="12" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                  <line x1="8" y1="23" x2="16" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                </svg>
                声音克隆
              </button>
            </div>
          </section>
        </div>

        <!-- 表情管理 -->
        <div v-if="activeTab === 'expression'" class="expression-management">
          <!-- 默认眼睛表情 -->
          <section class="settings-section">
            <h2 class="section-title">默认眼睛表情</h2>
            <div class="form-group">
              <select class="input-field" disabled>
                <option>选择默认表情（接口未实现）</option>
              </select>
              <button class="btn btn-secondary preview-btn" disabled>预览</button>
            </div>
          </section>

          <!-- 上传基础眼睛表情 -->
          <section class="settings-section">
            <h2 class="section-title">上传基础眼睛表情</h2>
            <div class="eye-parts-grid">
              <div class="eye-part-upload">
                <div class="upload-area">
                  <svg class="upload-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                  </svg>
                  <p class="upload-label">上眼睑</p>
                  <p class="upload-specs">PNG格式</p>
                  <p class="upload-specs">128 x 128</p>
                </div>
              </div>
              <div class="eye-part-upload">
                <div class="upload-area">
                  <svg class="upload-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                  </svg>
                  <p class="upload-label">下眼睑</p>
                  <p class="upload-specs">PNG格式</p>
                  <p class="upload-specs">128 x 128</p>
                </div>
              </div>
              <div class="eye-part-upload">
                <div class="upload-area">
                  <svg class="upload-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                  </svg>
                  <p class="upload-label">瞳孔</p>
                  <p class="upload-specs">PNG格式</p>
                  <p class="upload-specs">128 x 128</p>
                </div>
              </div>
              <div class="eye-part-upload">
                <div class="upload-area">
                  <svg class="upload-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                  </svg>
                  <p class="upload-label">虹膜</p>
                  <p class="upload-specs">PNG格式</p>
                  <p class="upload-specs">128 x 128</p>
                </div>
              </div>
            </div>
            <button class="btn btn-secondary preview-combine-btn" disabled>预览组合效果</button>
          </section>

          <!-- 表情映射 -->
          <section class="settings-section">
            <h2 class="section-title">表情映射</h2>
            <div class="expression-mapping">
              <div
                v-for="emotion in emotions"
                :key="emotion"
                class="emotion-item"
              >
                <span class="emotion-name">{{ emotion }}</span>
                <div class="emotion-actions">
                  <button class="btn btn-secondary small-btn" disabled>上传图片</button>
                  <button class="btn btn-secondary small-btn" disabled>预览</button>
                </div>
              </div>
            </div>
          </section>

          <!-- AI生成眼睛表情 -->
          <section class="settings-section">
            <h2 class="section-title">AI生成眼睛表情</h2>
            <textarea
              class="input-field textarea-field"
              placeholder="描述你想要的眼睛表情,例如:温柔的大眼睛,带有闪光效果..."
              rows="4"
              disabled
            ></textarea>
            <div class="ai-generate-actions">
              <button class="btn btn-primary generate-btn" disabled>
                <svg class="sparkle-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M12 2L14.5 8.5L21 11L14.5 13.5L12 20L9.5 13.5L3 11L9.5 8.5L12 2Z" fill="currentColor"/>
                </svg>
                生成
              </button>
              <button class="btn btn-secondary preview-btn" disabled>预览</button>
            </div>
          </section>

        </div>
      </main>

      <!-- 右侧边栏 -->
      <aside class="right-sidebar">
        <!-- 角色设定时显示对话测试 -->
        <div v-if="activeTab === 'role'" class="chat-container">
          <h3 class="chat-title">对话测试</h3>
          <div class="chat-messages" ref="chatMessagesRef">
            <div v-if="chatMessages.length === 0" class="chat-placeholder">
              <p>开始对话...</p>
            </div>
            <div
              v-for="(message, index) in chatMessages"
              :key="index"
              :class="['chat-message', message.role]"
            >
              <div class="message-content">
                <div class="message-text" v-html="formatMessage(message.content)"></div>
                <span v-if="message.role === 'assistant' && message.streaming" class="streaming-indicator">▋</span>
              </div>
            </div>
          </div>
          <div class="chat-input-area">
            <button class="mic-btn" disabled>
              <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z" fill="currentColor"/>
                <path d="M19 10v2a7 7 0 0 1-14 0v-2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                <line x1="12" y1="19" x2="12" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                <line x1="8" y1="23" x2="16" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
              </svg>
            </button>
            <input
              v-model="chatInput"
              type="text"
              class="chat-input"
              placeholder="输入消息..."
              :disabled="chatLoading"
              @keyup.enter="handleSendMessage"
            />
            <button
              class="send-btn"
              :disabled="chatLoading || !chatInput.trim()"
              @click="handleSendMessage"
            >
              <svg v-if="!chatLoading" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M22 2L11 13M22 2l-7 20-4-9-9-4 20-7z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
              <span v-else class="loading-spinner">...</span>
            </button>
          </div>
        </div>

        <!-- 表情管理时显示眼睛效果预览 -->
        <div v-if="activeTab === 'expression'" class="eye-preview-sidebar">
          <h3 class="preview-sidebar-title">眼睛效果预览</h3>
          <div class="eye-preview-container">
            <div class="eye-preview-placeholder">
              <svg class="eye-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="2"/>
                <circle cx="12" cy="12" r="4" fill="currentColor"/>
                <line x1="2" y1="12" x2="6" y2="12" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                <line x1="18" y1="12" x2="22" y2="12" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
              </svg>
              <p class="preview-hint">眼睛表情预览区域</p>
              <p class="preview-desc">选择或上传表情后可在此预览</p>
            </div>
          </div>
        </div>
      </aside>
    </div>

    <!-- 模板选择浮窗 -->
    <div v-if="showTemplateModal" class="modal-overlay" @click.self="showTemplateModal = false">
      <div class="template-modal">
        <div class="modal-header">
          <h2 class="modal-title">选择模板</h2>
          <button @click="showTemplateModal = false" class="close-btn">×</button>
        </div>
        <div v-if="loadingTemplates" class="template-loading">
          加载中...
        </div>
        <div v-else-if="templates.length === 0" class="template-empty">
          暂无模板
        </div>
        <div v-else class="template-grid">
          <div
            v-for="template in templates"
            :key="template.id"
            class="template-card"
            @click="selectTemplate(template)"
          >
            <h3 class="template-name">{{ template.agent_name || '未命名模板' }}</h3>
            <p class="template-desc">{{ template.description || '暂无描述' }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- 声音克隆模态窗口 -->
    <div v-if="showVoiceCloneModal" class="modal-overlay" @click.self="closeVoiceCloneModal">
      <div class="voice-clone-modal">
        <div class="modal-header">
          <h2 class="modal-title">声音克隆</h2>
          <button @click="closeVoiceCloneModal" class="close-btn">×</button>
        </div>

        <!-- 标签页切换 -->
        <div class="voice-clone-tabs">
          <button
            :class="['tab-btn', { active: voiceCloneMode === 'upload' }]"
            @click="voiceCloneMode = 'upload'"
          >
            上传音频
          </button>
          <button
            :class="['tab-btn', { active: voiceCloneMode === 'record' }]"
            @click="voiceCloneMode = 'record'"
          >
            实时录音
          </button>
        </div>

        <!-- 上传音频模式 -->
        <div v-if="voiceCloneMode === 'upload'" class="voice-clone-content">
          <div class="upload-area" @click="handleUploadClick" @dragover.prevent @drop.prevent="handleDrop">
            <input
              ref="fileInput"
              type="file"
              accept="audio/mp3,audio/wav,audio/m4a,.mp3,.wav,.m4a"
              @change="handleFileSelect"
              style="display: none"
            />
            <svg class="upload-icon" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
            </svg>
            <p class="upload-text">点击上传音频文件</p>
            <p class="upload-formats">支持 MP3, WAV, M4A 格式</p>
            <p v-if="uploadedFileName" class="uploaded-file">{{ uploadedFileName }}</p>
          </div>

          <div class="form-group">
            <label class="form-label">音色名称</label>
            <input
              v-model="voiceCloneForm.voiceName"
              type="text"
              class="input-field"
              placeholder="为你的音色命名"
            />
          </div>
        </div>

        <!-- 实时录音模式 -->
        <div v-if="voiceCloneMode === 'record'" class="voice-clone-content">
          <div class="recording-area">
            <div class="mic-icon-large">
              <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z" fill="currentColor"/>
                <path d="M19 10v2a7 7 0 0 1-14 0v-2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                <line x1="12" y1="19" x2="12" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                <line x1="8" y1="23" x2="16" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
              </svg>
            </div>
            <p class="recording-time">{{ recordingTime }}</p>
            <p class="recording-hint">{{ isRecording ? '录音中...' : '点击开始录音' }}</p>
            <button
              :class="['record-btn', { recording: isRecording }]"
              @click="toggleRecording"
            >
              <svg v-if="!isRecording" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z" fill="currentColor"/>
                <path d="M19 10v2a7 7 0 0 1-14 0v-2" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                <line x1="12" y1="19" x2="12" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
                <line x1="8" y1="23" x2="16" y2="23" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <rect x="6" y="6" width="12" height="12" rx="2" fill="currentColor"/>
              </svg>
              {{ isRecording ? '停止录音' : '开始录音' }}
            </button>
          </div>

          <div class="form-group">
            <label class="form-label">音色名称</label>
            <input
              v-model="voiceCloneForm.voiceName"
              type="text"
              class="input-field"
              placeholder="为你的音色命名"
            />
          </div>
        </div>

        <!-- 底部按钮 -->
        <div class="modal-actions">
          <button @click="closeVoiceCloneModal" class="btn btn-secondary">取消</button>
          <button @click="handleSaveVoice" class="btn btn-primary">保存音色</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { agentApi, voiceApi, agentTemplateApi, uploadApi, llmApi } from '@/api'
import { hasToken } from '@/utils/auth'
import { success, error } from '@/utils/toast'
import { getAvatarUrl } from '@/utils/avatar'

const router = useRouter()
const route = useRoute()

// 判断是创建还是编辑模式
const isCreateMode = computed(() => route.name === 'AgentCreate' || route.params.id === 'create')
const agentId = computed(() => route.params.id)

const activeTab = ref('role')
const saving = ref(false)
const loadingVoices = ref(false)
const loadingTemplates = ref(false)
const showTemplateModal = ref(false)
const showVoiceCloneModal = ref(false)
const voiceCloneMode = ref('upload') // 'upload' 或 'record'
const uploadedFileName = ref('')
const fileInput = ref(null)
const isRecording = ref(false)
const recordingTime = ref('00:00')
const recordingTimer = ref(null)
const recordingSeconds = ref(0)
const uploadingAvatar = ref(false)
const avatarInput = ref(null)
const avatarPreviewUrl = ref(null)
const currentAudio = ref(null)
const playingAudioId = ref(null)
const isPlaying = ref(false)
const chatMessages = ref([])
const chatInput = ref('')
const chatLoading = ref(false)
const chatMessagesRef = ref(null)

const voiceCloneForm = ref({
  voiceName: ''
})

const formData = ref({
  agent_name: '',
  system_prompt: '',
  tts_voice_id: '',
  avatar_url: ''
})

const voices = ref([])
const templates = ref([])

// 表情列表
const emotions = ref(['开心', '悲伤', '愤怒', '惊讶', '恐惧', '厌恶', '思考', '困惑'])

// 加载语音列表
const loadVoices = async () => {
  loadingVoices.value = true
  try {
    const response = await voiceApi.getClientVoiceList({
      page: 1,
      page_size: 100
    })
    voices.value = response.list || []
  } catch (error) {
    console.error('加载语音列表失败:', error)
    voices.value = []
  } finally {
    loadingVoices.value = false
  }
}

// 选择语音
const selectVoice = (voiceId) => {
  formData.value.tts_voice_id = voiceId
}

// 播放预览音频
const playPreview = (audioUrl, voiceId) => {
  // 如果正在播放同一个音频，则暂停
  if (playingAudioId.value === voiceId && isPlaying.value && currentAudio.value) {
    currentAudio.value.pause()
    currentAudio.value = null
    playingAudioId.value = null
    isPlaying.value = false
    return
  }
  
  // 如果正在播放其他音频，先停止
  if (currentAudio.value) {
    currentAudio.value.pause()
    currentAudio.value = null
  }
  
  // 拼接完整的音频 URL（使用和头像相同的 URL 前缀）
  const fullAudioUrl = getAvatarUrl(audioUrl)
  if (!fullAudioUrl) {
    error('音频 URL 无效')
    return
  }
  
  // 创建新的音频对象并播放
  const audio = new Audio(fullAudioUrl)
  currentAudio.value = audio
  playingAudioId.value = voiceId
  isPlaying.value = true
  
  audio.addEventListener('ended', () => {
    playingAudioId.value = null
    isPlaying.value = false
    currentAudio.value = null
  })
  
  audio.addEventListener('error', (error) => {
    console.error('音频播放失败:', error)
    error('音频播放失败')
    playingAudioId.value = null
    isPlaying.value = false
    currentAudio.value = null
  })
  
  audio.play().catch((err) => {
    console.error('播放音频失败:', err)
    error('播放音频失败: ' + (err.message || '未知错误'))
    playingAudioId.value = null
    isPlaying.value = false
    currentAudio.value = null
  })
}

// 加载模板列表
const loadTemplates = async () => {
  loadingTemplates.value = true
  try {
    const response = await agentTemplateApi.getAgentTemplateList({
      page: 1,
      page_size: 100
    })
    templates.value = response.list || []
  } catch (err) {
    console.error('加载模板列表失败:', err)
    error('加载模板列表失败: ' + (err.message || '未知错误'))
    templates.value = []
  } finally {
    loadingTemplates.value = false
  }
}

// 选择模板
const selectTemplate = async (template) => {
  try {
    // 如果模板详情未完整，获取详情
    let templateDetail = template
    if (!template.system_prompt && template.id) {
      templateDetail = await agentTemplateApi.getAgentTemplateDetail(template.id)
    }
    
    // 填入名称和提示词
    formData.value.agent_name = templateDetail.agent_name || ''
    formData.value.system_prompt = templateDetail.system_prompt || ''
    
    // 如果模板有头像，填入头像
    if (templateDetail.avatar_url) {
      formData.value.avatar_url = templateDetail.avatar_url
      avatarPreviewUrl.value = getAvatarUrl(templateDetail.avatar_url)
    }
    
    showTemplateModal.value = false
    success('模板已应用')
  } catch (err) {
    console.error('应用模板失败:', err)
    error('应用模板失败: ' + (err.message || '未知错误'))
  }
}

// 打开模板选择模态窗口
const handleOpenTemplateModal = async () => {
  showTemplateModal.value = true
  // 如果模板列表为空，加载模板
  if (templates.value.length === 0) {
    await loadTemplates()
  }
}

// 触发头像上传
const triggerAvatarUpload = () => {
  avatarInput.value?.click()
}

// 处理头像文件选择
const handleAvatarFileSelect = async (event) => {
  const file = event.target.files[0]
  if (!file) {
    return
  }
  
  // 验证文件类型
  const validTypes = ['image/jpeg', 'image/png', 'image/jpg']
  if (!validTypes.includes(file.type)) {
    error('请选择 JPG 或 PNG 格式的图片')
    return
  }
  
  // 验证文件大小（2MB）
  const maxSize = 2 * 1024 * 1024 // 2MB
  if (file.size > maxSize) {
    error('图片大小不能超过 2MB')
    return
  }
  
  uploadingAvatar.value = true
  try {
    // 上传文件
    const response = await uploadApi.uploadAgentAvatar(file, agentId.value)
    
    // 保存返回的 key 作为 avatar_url
    formData.value.avatar_url = response.key || response.url
    
    // 更新预览 URL
    avatarPreviewUrl.value = getAvatarUrl(formData.value.avatar_url)
    
    success('头像上传成功')
  } catch (err) {
    console.error('上传头像失败:', err)
    error('上传头像失败: ' + (err.message || '未知错误'))
  } finally {
    uploadingAvatar.value = false
    // 清空文件输入框，允许重复选择同一文件
    if (avatarInput.value) {
      avatarInput.value.value = ''
    }
  }
}

// 加载智能体详情（编辑模式）
const loadAgent = async () => {
  if (isCreateMode.value) {
    return
  }
  
  try {
    // 由于没有detail接口，从列表接口获取
    const response = await agentApi.getAgentList({
      page: 1,
      page_size: 100
    })
    const agent = response.list?.find(a => a.id === agentId.value)
    if (agent) {
      formData.value = {
        agent_name: agent.agent_name || '',
        system_prompt: agent.system_prompt || '',
        tts_voice_id: agent.tts_voice_id || '',
        avatar_url: agent.avatar_url || ''
      }
      
      // 设置头像预览
      if (agent.avatar_url) {
        avatarPreviewUrl.value = getAvatarUrl(agent.avatar_url)
      } else {
        avatarPreviewUrl.value = null
      }
    } else {
      error('未找到该智能体')
      router.push('/vendor/agents')
    }
  } catch (error) {
    console.error('加载智能体详情失败:', error)
    error('加载智能体详情失败: ' + (error.message || '未知错误'))
    router.push('/vendor/agents')
  }
}

// 保存
const handleSave = async () => {
  if (!formData.value.agent_name) {
    error('请输入智能体名称')
    return
  }
  
  saving.value = true
  try {
    const data = {
      agent_name: formData.value.agent_name,
      system_prompt: formData.value.system_prompt || '',
      tts_voice_id: formData.value.tts_voice_id || '',
      avatar_url: formData.value.avatar_url || ''
    }
    
    if (isCreateMode.value) {
      await agentApi.createAgent(data)
      success('创建成功')
    } else {
      await agentApi.updateAgent(agentId.value, data)
      success('更新成功')
    }
    
    router.push('/vendor/agents')
  } catch (error) {
    console.error('保存智能体失败:', error)
    error('保存失败: ' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

// 返回
const goBack = () => {
  router.push('/vendor/agents')
}

// 声音克隆相关函数
const closeVoiceCloneModal = () => {
  showVoiceCloneModal.value = false
  voiceCloneForm.value.voiceName = ''
  uploadedFileName.value = ''
  if (isRecording.value) {
    stopRecording()
  }
}

const handleUploadClick = () => {
  fileInput.value?.click()
}

const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) {
    uploadedFileName.value = file.name
  }
}

const handleDrop = (event) => {
  const file = event.dataTransfer.files[0]
  if (file && (file.type.startsWith('audio/') || ['.mp3', '.wav', '.m4a'].some(ext => file.name.toLowerCase().endsWith(ext)))) {
    uploadedFileName.value = file.name
  }
}

const toggleRecording = () => {
  if (isRecording.value) {
    stopRecording()
  } else {
    startRecording()
  }
}

const startRecording = () => {
  isRecording.value = true
  recordingSeconds.value = 0
  recordingTimer.value = setInterval(() => {
    recordingSeconds.value++
    const minutes = Math.floor(recordingSeconds.value / 60)
    const seconds = recordingSeconds.value % 60
    recordingTime.value = `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
  }, 1000)
}

const stopRecording = () => {
  isRecording.value = false
  if (recordingTimer.value) {
    clearInterval(recordingTimer.value)
    recordingTimer.value = null
  }
}

const handleSaveVoice = () => {
  if (!voiceCloneForm.value.voiceName.trim()) {
    error('请输入音色名称')
    return
  }
  
  if (voiceCloneMode.value === 'upload' && !uploadedFileName.value) {
    error('请上传音频文件')
    return
  }
  
  if (voiceCloneMode.value === 'record' && recordingSeconds.value === 0) {
    error('请先录制音频')
    return
  }
  
  // 这里只是模拟保存，实际应该调用API
  success(`音色 "${voiceCloneForm.value.voiceName}" 保存成功！`)
  closeVoiceCloneModal()
}

// 格式化消息内容（转义 HTML，保留换行）
const formatMessage = (text) => {
  if (!text) return ''
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/\n/g, '<br>')
}

// 滚动到底部
const scrollToBottom = () => {
  if (chatMessagesRef.value) {
    setTimeout(() => {
      chatMessagesRef.value.scrollTop = chatMessagesRef.value.scrollHeight
    }, 0)
  }
}

// 发送消息
const handleSendMessage = async () => {
  const message = chatInput.value.trim()
  if (!message || chatLoading.value) {
    return
  }
  
  // 检查是否有系统提示词
  if (!formData.value.system_prompt) {
    error('请先设置智能体的 Prompt')
    return
  }
  
  // 添加用户消息
  chatMessages.value.push({
    role: 'user',
    content: message
  })
  
  // 清空输入框
  chatInput.value = ''
  scrollToBottom()
  
  // 添加助手消息占位符
  const assistantMessageIndex = chatMessages.value.length
  chatMessages.value.push({
    role: 'assistant',
    content: '',
    streaming: true
  })
  
  chatLoading.value = true
  scrollToBottom()
  
  try {
    await llmApi.streamChat(
      {
        system_prompt: formData.value.system_prompt,
        prompt: message
      },
      {
        onChunk: (chunk) => {
          // 更新最后一条助手消息
          if (chatMessages.value[assistantMessageIndex]) {
            chatMessages.value[assistantMessageIndex].content += chunk
            scrollToBottom()
          }
        },
        onComplete: () => {
          if (chatMessages.value[assistantMessageIndex]) {
            chatMessages.value[assistantMessageIndex].streaming = false
          }
          chatLoading.value = false
          scrollToBottom()
        },
        onError: (err) => {
          console.error('对话失败:', err)
          error('对话失败: ' + (err.message || '未知错误'))
          if (chatMessages.value[assistantMessageIndex]) {
            chatMessages.value[assistantMessageIndex].content = '对话失败，请重试'
            chatMessages.value[assistantMessageIndex].streaming = false
          }
          chatLoading.value = false
          scrollToBottom()
        }
      }
    )
  } catch (err) {
    console.error('发送消息失败:', err)
    if (chatMessages.value[assistantMessageIndex]) {
      chatMessages.value[assistantMessageIndex].content = '发送失败，请重试'
      chatMessages.value[assistantMessageIndex].streaming = false
    }
    chatLoading.value = false
    scrollToBottom()
  }
}

onMounted(() => {
  if (!hasToken()) {
    router.push('/vendor/login')
    return
  }
  loadVoices()
  loadAgent()
})

onBeforeUnmount(() => {
  // 清理录音定时器
  if (recordingTimer.value) {
    clearInterval(recordingTimer.value)
    recordingTimer.value = null
  }
  // 清理音频播放
  if (currentAudio.value) {
    currentAudio.value.pause()
    currentAudio.value = null
  }
})
</script>

<style scoped>
.agent-edit-container {
  min-height: 100vh;
  background-color: #f5f5f5;
}

.edit-header {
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

.back-btn {
  padding: 8px 16px;
}

.header-title {
  display: flex;
  flex-direction: column;
}

.main-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.subtitle {
  font-size: 14px;
  color: #666;
  margin: 4px 0 0 0;
}

.save-btn {
  padding: 10px 24px;
}

.edit-content {
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  padding: 30px;
  gap: 30px;
}

.sidebar {
  width: 200px;
  flex-shrink: 0;
}

.nav-menu {
  display: flex;
  flex-direction: column;
  gap: 8px;
  background: white;
  border-radius: 8px;
  padding: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.nav-item {
  padding: 12px 16px;
  border: none;
  background: transparent;
  border-radius: 6px;
  cursor: pointer;
  font-size: 14px;
  text-align: left;
  color: #666;
  transition: all 0.3s;
}

.nav-item:hover {
  background-color: #f1f3f4;
}

.nav-item.active {
  background-color: #667eea;
  color: white;
}

.main-content {
  flex: 1;
  background: white;
  border-radius: 8px;
  padding: 30px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.right-sidebar {
  width: 350px;
  flex-shrink: 0;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
}

.chat-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 20px;
}

.chat-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
}

.chat-messages {
  flex: 1;
  min-height: 400px;
  max-height: 600px;
  border: 1px solid #e8eaed;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
  background-color: #fafafa;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.chat-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #999;
  font-size: 14px;
}

.chat-message {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.chat-message.user {
  align-items: flex-end;
}

.chat-message.assistant {
  align-items: flex-start;
}

.message-content {
  max-width: 80%;
  padding: 12px 16px;
  border-radius: 12px;
  word-wrap: break-word;
  line-height: 1.5;
}

.chat-message.user .message-content {
  background-color: #667eea;
  color: white;
  border-bottom-right-radius: 4px;
}

.chat-message.assistant .message-content {
  background-color: white;
  color: #333;
  border: 1px solid #e8eaed;
  border-bottom-left-radius: 4px;
}

.message-text {
  font-size: 14px;
  white-space: pre-wrap;
}

.streaming-indicator {
  display: inline-block;
  animation: blink 1s infinite;
  color: #667eea;
  font-weight: bold;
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

.chat-input-area {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid #e8eaed;
  border-radius: 8px;
  padding: 8px;
}

.mic-btn,
.send-btn {
  width: 36px;
  height: 36px;
  border: none;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #666;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.mic-btn:hover,
.send-btn:hover {
  background-color: #f1f3f4;
}

.mic-btn svg,
.send-btn svg {
  width: 20px;
  height: 20px;
}

.chat-input {
  flex: 1;
  border: none;
  outline: none;
  padding: 8px 12px;
  font-size: 14px;
  color: #333;
}

.chat-input:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.chat-input::placeholder {
  color: #999;
}

.send-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.loading-spinner {
  display: inline-block;
  animation: spin 1s linear infinite;
  font-size: 16px;
  font-weight: bold;
}

@keyframes spin {
  0% {
    transform: rotate(0deg);
  }
  100% {
    transform: rotate(360deg);
  }
}

.settings-section {
  margin-bottom: 40px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.template-btn {
  padding: 8px 16px;
}

.worldview-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.avatar-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.avatar-upload {
  display: flex;
  align-items: center;
  gap: 16px;
}

.avatar-preview {
  width: 120px;
  height: 120px;
  border-radius: 8px;
  border: 2px dashed #dadce0;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #fafafa;
  overflow: hidden;
}

.avatar-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #999;
}

.avatar-placeholder svg {
  width: 48px;
  height: 48px;
}

.upload-btn {
  padding: 10px 20px;
}

.upload-hint {
  font-size: 12px;
  color: #999;
  margin: 0;
}

.form-label {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.input-field {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  font-size: 14px;
  transition: border-color 0.3s;
}

.input-field:focus {
  outline: none;
  border-color: #667eea;
}

.textarea-field {
  resize: vertical;
  font-family: inherit;
  min-height: 120px;
}

.voice-selection {
  margin-top: 30px;
  padding-top: 30px;
  border-top: 1px solid #e8eaed;
}

.voice-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 16px 0;
}

.loading-voices,
.no-voices {
  text-align: center;
  padding: 40px 20px;
  color: #999;
  font-size: 14px;
}

.voice-selection-container {
  border: 1px solid #dadce0;
  border-radius: 8px;
  background: #fafafa;
  padding: 16px;
  max-height: 450px;
  overflow-y: auto;
}

.voice-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  min-width: 0;
}

.voice-btn {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid #dadce0;
  border-radius: 6px;
  background: white;
  cursor: pointer;
  font-size: 14px;
  color: #333;
  transition: all 0.3s;
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
}

.voice-btn:hover {
  border-color: #667eea;
  background-color: #f0f4ff;
}

.voice-btn.active {
  background-color: #667eea;
  border-color: #667eea;
  color: white;
}

.voice-name {
  flex: 1;
  text-align: left;
  overflow: visible;
  white-space: normal;
  word-wrap: break-word;
  word-break: break-all;
  min-width: 0;
  line-height: 1.4;
}

.play-btn {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  transition: background-color 0.3s;
  flex-shrink: 0;
  padding: 0;
  color: inherit;
}

.play-btn:hover {
  background-color: rgba(0, 0, 0, 0.05);
}

.play-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.voice-btn.active .play-btn:hover {
  background-color: rgba(255, 255, 255, 0.2);
}

.play-icon,
.pause-icon {
  width: 18px;
  height: 18px;
  opacity: 0.7;
  flex-shrink: 0;
}

.voice-clone {
  margin-top: 30px;
  padding-top: 30px;
  border-top: 1px solid #e8eaed;
  display: flex;
  align-items: center;
  gap: 12px;
}

.clone-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
}

.mic-icon {
  width: 18px;
  height: 18px;
}

.clone-hint {
  font-size: 12px;
  color: #999;
  margin: 0;
}

/* 声音克隆模态窗口 */
.voice-clone-modal {
  background: white;
  border-radius: 12px;
  padding: 0;
  min-width: 500px;
  max-width: 90%;
  max-height: 90vh;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.voice-clone-tabs {
  display: flex;
  border-bottom: 1px solid #e8eaed;
  padding: 0 24px;
}

.tab-btn {
  flex: 1;
  padding: 16px 24px;
  border: none;
  background: transparent;
  font-size: 14px;
  color: #666;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  transition: all 0.3s;
}

.tab-btn:hover {
  color: #333;
}

.tab-btn.active {
  color: #667eea;
  border-bottom-color: #667eea;
  font-weight: 500;
}

.voice-clone-content {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* 上传音频区域 */
.upload-area {
  border: 2px dashed #dadce0;
  border-radius: 8px;
  padding: 60px 20px;
  text-align: center;
  cursor: pointer;
  transition: all 0.3s;
  background-color: #fafafa;
  position: relative;
}

.upload-area:hover {
  border-color: #667eea;
  background-color: #f0f4ff;
}

.upload-icon {
  width: 48px;
  height: 48px;
  color: #999;
  margin: 0 auto 16px;
}

.upload-text {
  font-size: 16px;
  font-weight: 500;
  color: #333;
  margin: 0 0 8px 0;
}

.upload-formats {
  font-size: 13px;
  color: #666;
  margin: 0;
}

.uploaded-file {
  margin-top: 12px;
  font-size: 14px;
  color: #667eea;
  font-weight: 500;
}

/* 录音区域 */
.recording-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  padding: 40px 20px;
}

.mic-icon-large {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  background-color: #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #666;
}

.mic-icon-large svg {
  width: 60px;
  height: 60px;
}

.recording-time {
  font-size: 32px;
  font-weight: 600;
  color: #333;
  margin: 0;
  font-variant-numeric: tabular-nums;
}

.recording-hint {
  font-size: 14px;
  color: #666;
  margin: 0;
}

.record-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 32px;
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s;
  background-color: #f44336;
  color: white;
}

.record-btn:hover {
  background-color: #d32f2f;
}

.record-btn.recording {
  background-color: #4caf50;
}

.record-btn.recording:hover {
  background-color: #388e3c;
}

.record-btn svg {
  width: 20px;
  height: 20px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 20px 24px;
  border-top: 1px solid #e8eaed;
  margin-top: auto;
}

.expression-management {
  display: flex;
  flex-direction: column;
  gap: 30px;
}

.eye-parts-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}

.eye-part-upload {
  border: 2px dashed #dadce0;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  background-color: #fafafa;
}

.upload-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.upload-icon {
  width: 32px;
  height: 32px;
  color: #999;
}

.upload-label {
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin: 0;
}

.upload-specs {
  font-size: 12px;
  color: #666;
  margin: 0;
}

.preview-combine-btn {
  padding: 10px 20px;
}

.expression-mapping {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.emotion-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border: 1px solid #e8eaed;
  border-radius: 6px;
  background-color: #fafafa;
}

.emotion-name {
  font-size: 14px;
  color: #333;
  font-weight: 500;
}

.emotion-actions {
  display: flex;
  gap: 8px;
}

.small-btn {
  padding: 6px 12px;
  font-size: 12px;
}

.ai-generate-actions {
  display: flex;
  gap: 12px;
  margin-top: 12px;
}

.generate-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
}

.sparkle-icon {
  width: 16px;
  height: 16px;
}

.preview-btn {
  padding: 10px 20px;
}

.eye-preview-sidebar {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 20px;
}

.preview-sidebar-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
}

.eye-preview-container {
  flex: 1;
  border: 2px dashed #dadce0;
  border-radius: 8px;
  padding: 40px 20px;
  background-color: #fafafa;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}

.eye-preview-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
  text-align: center;
}

.eye-icon {
  width: 80px;
  height: 80px;
  color: #999;
}

.preview-hint {
  font-size: 16px;
  font-weight: 500;
  color: #666;
  margin: 0;
}

.preview-desc {
  font-size: 14px;
  color: #999;
  margin: 0;
}

/* 模板选择浮窗 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.template-modal {
  background: white;
  border-radius: 12px;
  padding: 24px;
  min-width: 600px;
  max-width: 90%;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.modal-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.close-btn {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  font-size: 24px;
  color: #666;
  cursor: pointer;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.close-btn:hover {
  background-color: #f1f3f4;
}

.template-loading,
.template-empty {
  text-align: center;
  padding: 60px 20px;
  color: #999;
  font-size: 14px;
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.template-card {
  border: 2px solid #e8eaed;
  border-radius: 8px;
  padding: 16px;
  cursor: pointer;
  transition: all 0.3s;
  background: white;
}

.template-card:hover {
  border-color: #667eea;
  box-shadow: 0 4px 8px rgba(102, 126, 234, 0.1);
  transform: translateY(-2px);
}

.template-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.template-desc {
  font-size: 13px;
  color: #666;
  margin: 0;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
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

.btn-secondary:hover:not(:disabled) {
  background-color: #e8eaed;
}

.btn-secondary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
