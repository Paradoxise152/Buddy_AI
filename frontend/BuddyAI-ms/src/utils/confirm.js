/**
 * 确认对话框工具函数
 * 提供统一的确认对话框调用接口
 */

import { createApp } from 'vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'

/**
 * 显示确认对话框
 * @param {string} message - 确认消息
 * @param {string} title - 对话框标题，默认 '确认'
 * @returns {Promise<boolean>} 用户点击确定返回 true，取消返回 false
 */
export function confirm(message, title = '确认') {
  return new Promise((resolve) => {
    const container = document.createElement('div')
    document.body.appendChild(container)

    const app = createApp(ConfirmDialog, {
      message,
      title,
      onConfirm: () => {
        resolve(true)
        app.unmount()
        document.body.removeChild(container)
      },
      onCancel: () => {
        resolve(false)
        app.unmount()
        document.body.removeChild(container)
      }
    })

    app.mount(container)
  })
}

export default { confirm }
