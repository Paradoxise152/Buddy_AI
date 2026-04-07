<template>
  <div class="modal-overlay" @click.self="$emit('close')">
    <div class="modal-content voice-modal">
      <div class="modal-header">
        <h2 class="modal-title">音色管理</h2>
        <button @click="handleAddVoice" class="btn btn-primary add-voice-btn">
          + 添加音色
        </button>
      </div>
      
      <div class="voice-list" v-if="!showAddForm && !showEditForm">
        <div v-if="loading" class="loading-state">加载中...</div>
        <div v-else-if="voices.length === 0" class="empty-state">暂无音色数据</div>
        <div v-else class="voice-items">
          <div
            v-for="voice in voices"
            :key="voice.id"
            class="voice-item"
          >
            <div class="voice-info">
              <h3 class="voice-name">{{ voice.name }}</h3>
              <p class="voice-description">{{ voice.remark || '-' }}</p>
            </div>
            <div class="voice-actions">
              <!-- 试听按钮 -->
              <button
                v-if="voice.preview_audio"
                @click="handlePreviewAudio(voice)"
                class="action-btn preview-btn"
                :class="{ playing: playingAudioId === voice.id }"
                :title="playingAudioId === voice.id ? '停止播放' : '试听'"
              >
                <svg v-if="playingAudioId === voice.id" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M6 4h4v16H6V4zm8 0h4v16h-4V4z" fill="currentColor"/>
                </svg>
                <svg v-else viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M8 5v14l11-7z" fill="currentColor"/>
                </svg>
              </button>
              <!-- iOS 风格切换开关 -->
              <label class="ios-toggle-switch">
                <input
                  type="checkbox"
                  :checked="voice.status === 1"
                  @change="handleToggleStatus(voice)"
                  :disabled="togglingStatus[voice.id]"
                />
                <span class="ios-toggle-slider"></span>
              </label>
              <button
                @click="handleEditVoice(voice)"
                class="action-btn edit-btn"
                title="编辑"
              >
                <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                  <path d="M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04c.39-.39.39-1.02 0-1.41l-2.34-2.34c-.39-.39-1.02-.39-1.41 0l-1.83 1.83 3.75 3.75 1.83-1.83z" fill="currentColor"/>
                </svg>
              </button>
              <button
                @click="handleDeleteVoice(voice.id)"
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
      
      <!-- 添加/编辑音色表单 -->
      <div v-if="showAddForm || showEditForm" class="voice-form-container">
        <h3 class="form-title">{{ showEditForm ? '编辑音色' : '添加音色' }}</h3>
        <form @submit.prevent="handleSave" class="voice-form">
          <div class="form-group">
            <label class="form-label">音色名称</label>
            <input
              v-model="formData.name"
              type="text"
              class="input-field"
              placeholder="请输入音色名称"
              required
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">音色描述</label>
            <textarea
              v-model="formData.remark"
              class="input-field textarea-field"
              placeholder="请输入音色描述"
              rows="4"
            ></textarea>
          </div>
          
          <div class="form-group">
            <label class="form-label">TTS 模型ID</label>
            <input
              v-model="formData.tts_model_id"
              type="text"
              class="input-field"
              placeholder="请输入 TTS 模型ID"
              :required="!showEditForm"
            />
          </div>
          
          <div class="form-group">
            <label class="form-label">TTS 音色标识</label>
            <input
              v-model="formData.tts_voice"
              type="text"
              class="input-field"
              placeholder="请输入 TTS 音色标识"
              :required="!showEditForm"
            />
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
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { voiceApi } from '@/api'
import toast from '@/utils/toast'

const emit = defineEmits(['close'])

const voices = ref([])
const loading = ref(false)
const showAddForm = ref(false)
const showEditForm = ref(false)
const editingVoice = ref(null)
const saving = ref(false)
const togglingStatus = ref({}) // 记录正在切换状态的音色ID
const playingAudioId = ref(null) // 当前正在播放的音频ID
const audioElement = ref(null) // 音频元素引用

const formData = ref({
  name: '',
  remark: '',
  tts_model_id: '',
  tts_voice: '',
  languages: '',
  reference_audio: '',
  reference_text: '',
  voice_demo: '',
  sort: 0
})

// 加载音色列表
const loadVoices = async () => {
  loading.value = true
  try {
    const response = await voiceApi.getVoiceList({
      page: 1,
      page_size: 100
    })
    
    // 处理响应数据，适配不同的响应格式
    voices.value = response.data || response.list || response.items || []
  } catch (error) {
    console.error('加载音色列表失败:', error)
    toast.error('加载音色列表失败: ' + (error.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

// 添加音色
const handleAddVoice = () => {
  formData.value = {
    name: '',
    remark: '',
    tts_model_id: '',
    tts_voice: '',
    languages: '',
    reference_audio: '',
    reference_text: '',
    voice_demo: '',
    sort: 0
  }
  showAddForm.value = true
  showEditForm.value = false
}

// 编辑音色
const handleEditVoice = (voice) => {
  editingVoice.value = voice
  formData.value = {
    name: voice.name || '',
    remark: voice.remark || '',
    tts_model_id: voice.tts_model_id || '',
    tts_voice: voice.tts_voice || '',
    languages: voice.languages || '',
    reference_audio: voice.reference_audio || '',
    reference_text: voice.reference_text || '',
    voice_demo: voice.voice_demo || '',
    sort: voice.sort || 0
  }
  showEditForm.value = true
  showAddForm.value = false
}

// 删除音色
const handleDeleteVoice = async (id) => {
  if (!confirm('确定要删除这个音色吗？')) {
    return
  }
  
  try {
    await voiceApi.deleteVoice(id)
    toast.success('删除成功')
    await loadVoices()
  } catch (error) {
    console.error('删除音色失败:', error)
    toast.error('删除音色失败: ' + (error.message || '未知错误'))
  }
}

// 保存音色（添加或更新）
const handleSave = async () => {
  saving.value = true
  try {
    if (showEditForm.value && editingVoice.value) {
      // 更新音色
      await voiceApi.updateVoice(editingVoice.value.id, formData.value)
      toast.success('更新成功')
    } else {
      // 创建音色
      await voiceApi.createVoice(formData.value)
      toast.success('添加成功')
    }
    
    // 重置表单并刷新列表
    showAddForm.value = false
    showEditForm.value = false
    editingVoice.value = null
    await loadVoices()
  } catch (error) {
    console.error('保存音色失败:', error)
    toast.error('保存音色失败: ' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

// 试听音色
const handlePreviewAudio = (voice) => {
  if (!voice.preview_audio) {
    toast.error('该音色暂无试听音频')
    return
  }
  
  // 如果点击的是当前正在播放的音频，则停止播放
  if (playingAudioId.value === voice.id && audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
    playingAudioId.value = null
    return
  }
  
  // 停止之前播放的音频
  if (audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
  }
  
  // 构建完整的音频 URL
  const COS_BASE_URL = 'https://cn-buddy-ai-1325519451.cos.ap-shanghai.myqcloud.com/'
  let audioUrl = voice.preview_audio
  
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
  playingAudioId.value = voice.id
  
  // 播放结束时的处理
  audio.onended = () => {
    playingAudioId.value = null
    audioElement.value = null
  }
  
  // 播放错误处理
  audio.onerror = () => {
    toast.error('音频播放失败，请检查音频文件')
    playingAudioId.value = null
    audioElement.value = null
  }
  
  // 开始播放
  audio.play().catch(error => {
    console.error('播放音频失败:', error)
    toast.error('播放音频失败: ' + (error.message || '未知错误'))
    playingAudioId.value = null
    audioElement.value = null
  })
}

// 切换音色启用/禁用状态
const handleToggleStatus = async (voice) => {
  const voiceId = voice.id
  const isEnabled = voice.status === 1
  const newStatus = isEnabled ? 2 : 1
  
  // 设置切换中状态
  togglingStatus.value[voiceId] = true
  
  try {
    if (isEnabled) {
      // 当前是启用状态，执行禁用操作
      await voiceApi.disableVoice(voiceId)
      toast.success('音色已禁用')
    } else {
      // 当前是禁用状态，执行启用操作
      await voiceApi.enableVoice(voiceId)
      toast.success('音色已启用')
    }
    
    // 更新本地状态
    voice.status = newStatus
  } catch (error) {
    console.error('切换音色状态失败:', error)
    toast.error('切换音色状态失败: ' + (error.message || '未知错误'))
  } finally {
    // 清除切换中状态
    togglingStatus.value[voiceId] = false
  }
}

// 取消操作
const handleCancel = () => {
  showAddForm.value = false
  showEditForm.value = false
  editingVoice.value = null
  formData.value = {
    name: '',
    remark: '',
    tts_model_id: '',
    tts_voice: '',
    languages: '',
    reference_audio: '',
    reference_text: '',
    voice_demo: '',
    sort: 0
  }
}

onMounted(() => {
  loadVoices()
})

// 组件卸载时停止音频播放
onBeforeUnmount(() => {
  if (audioElement.value) {
    audioElement.value.pause()
    audioElement.value = null
  }
  playingAudioId.value = null
})
</script>

<style scoped>
.voice-modal {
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

.add-voice-btn {
  display: flex;
  align-items: center;
  gap: 8px;
}

.voice-list {
  min-height: 200px;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

.voice-items {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.voice-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  background: #f9f9f9;
  border-radius: 8px;
  border: 1px solid #e8eaed;
  transition: all 0.3s;
}

.voice-item:hover {
  background: #f1f3f4;
  border-color: #dadce0;
}

.voice-info {
  flex: 1;
  min-width: 0;
}

.voice-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.voice-description {
  font-size: 14px;
  color: #666;
  margin: 0;
  word-break: break-word;
}

.voice-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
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

.preview-btn {
  color: #5f6368;
}

.preview-btn:hover {
  background-color: #e8f0fe;
  color: #1a73e8;
}

.preview-btn.playing {
  background-color: #e8f0fe;
  color: #1a73e8;
}

.voice-form-container {
  padding: 20px 0;
}

.form-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
}

.voice-form {
  display: flex;
  flex-direction: column;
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
  margin-right: 8px;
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
