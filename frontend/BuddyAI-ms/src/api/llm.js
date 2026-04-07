import { getToken } from '@/utils/auth'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

/**
 * LLM 流式对话 API
 */

/**
 * 流式对话接口
 * @param {Object} data - 请求数据
 * @param {string} data.system_prompt - 系统提示词（智能体设定）
 * @param {string} data.prompt - 用户消息
 * @param {Function} onChunk - 接收数据块的回调函数 (chunk: string) => void
 * @param {Function} onComplete - 完成回调函数 () => void
 * @param {Function} onError - 错误回调函数 (error: Error) => void
 * @returns {Promise<void>}
 */
export function streamChat(data, { onChunk, onComplete, onError }) {
  return new Promise(async (resolve, reject) => {
    try {
      const token = getToken()
      const headers = {
        'Content-Type': 'application/json'
      }
      if (token) {
        headers.Authorization = `Bearer ${token}`
      }

      const response = await fetch(`${BASE_URL}/manage/client/llm/stream`, {
        method: 'POST',
        headers,
        body: JSON.stringify(data)
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        const error = new Error(errorData.message || errorData.error || `HTTP ${response.status}`)
        error.status = response.status
        if (onError) onError(error)
        reject(error)
        return
      }

      const reader = response.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        
        if (done) {
          // 处理缓冲区中剩余的数据
          if (buffer.trim()) {
            processBuffer(buffer)
          }
          if (onComplete) onComplete()
          resolve()
          break
        }

        // 解码数据块
        buffer += decoder.decode(value, { stream: true })
        
        // 按行分割处理
        const lines = buffer.split('\n')
        // 保留最后一个可能不完整的行
        buffer = lines.pop() || ''

        // 处理每一行
        for (const line of lines) {
          processLine(line)
        }
      }
      
      function processLine(line) {
        const trimmedLine = line.trim()
        if (!trimmedLine) {
          return
        }
        
        // 忽略 event:message 和其他元数据行
        if (trimmedLine.startsWith('event:') || trimmedLine.startsWith('id:') || trimmedLine.startsWith(':')) {
          return
        }
        
        // 处理 data: 开头的行（支持 data: 和 data: 两种格式）
        if (trimmedLine.startsWith('data:')) {
          // 移除 'data:' 前缀（可能有空格也可能没有）
          const data = trimmedLine.slice(5).trim()
          
          // 忽略空数据和结束标记
          if (data && data !== '[DONE]') {
            // 直接使用数据内容作为文本
            if (onChunk) {
              onChunk(data)
            }
          }
        }
      }
      
      function processBuffer(buffer) {
        // 处理缓冲区中剩余的数据
        if (buffer.trim()) {
          processLine(buffer)
        }
      }
    } catch (error) {
      if (onError) onError(error)
      reject(error)
    }
  })
}

export default {
  streamChat
}
