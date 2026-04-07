/**
 * 通用接口相关 API
 */

import { getToken } from '../utils/auth'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://192.168.110.68:8080'

/**
 * 流式对话测试接口
 * @param {Object} data - 请求数据
 * @param {string} data.system_prompt - 系统提示词（智能体人设）
 * @param {string} data.prompt - 用户消息
 * @param {Function} onMessage - 消息回调函数，接收解析后的消息内容
 * @param {Function} onError - 错误回调函数
 * @param {Function} onComplete - 完成回调函数
 * @returns {Promise<void>}
 */
export async function testLLMStream(data, { onMessage, onError, onComplete }) {
  const token = getToken()
  const headers = {
    'Content-Type': 'application/json'
  }
  
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }
  
  try {
    const response = await fetch(`${BASE_URL}/api/v1/common/test/llm/stream`, {
      method: 'POST',
      headers,
      body: JSON.stringify(data)
    })
    
    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}))
      throw new Error(errorData.message || `HTTP error! status: ${response.status}`)
    }
    
    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    
    while (true) {
      const { done, value } = await reader.read()
      
      if (done) {
        if (onComplete) onComplete()
        break
      }
      
      // 解码数据块
      buffer += decoder.decode(value, { stream: true })
      
      // 处理完整的 SSE 消息
      const lines = buffer.split('\n')
      buffer = lines.pop() || '' // 保留最后一个不完整的行
      
      let currentEvent = null
      for (const line of lines) {
        const trimmedLine = line.trim()
        
        // 跳过空行
        if (!trimmedLine) {
          continue
        }
        
        if (trimmedLine.startsWith('event:')) {
          // 记录当前事件类型
          currentEvent = trimmedLine.substring(6).trim()
        } else if (trimmedLine.startsWith('data:')) {
          // 提取 data 后的内容（去掉 "data:" 前缀）
          const content = trimmedLine.substring(5).trim()
          // 只有当事件是 message 且有内容时才回调
          if (currentEvent === 'message' && content && onMessage) {
            onMessage(content)
          }
          // 重置事件类型
          currentEvent = null
        }
      }
    }
  } catch (error) {
    console.error('流式对话请求失败:', error)
    if (onError) {
      onError(error)
    } else {
      throw error
    }
  }
}

export default {
  testLLMStream
}
