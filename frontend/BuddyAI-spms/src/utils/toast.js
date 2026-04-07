/**
 * Toast 通知工具函数
 * 提供统一的 toast 调用接口
 */

import { createApp } from 'vue'
import ToastContainer from '../components/ToastContainer.vue'

// 创建全局 toast 容器实例
let toastContainerApp = null
let toastContainerInstance = null

// 初始化 toast 容器
const initToastContainer = () => {
  if (toastContainerApp) {
    return toastContainerInstance
  }

  const container = document.createElement('div')
  document.body.appendChild(container)

  toastContainerApp = createApp(ToastContainer)
  toastContainerInstance = toastContainerApp.mount(container)

  return toastContainerInstance
}

// 确保容器已初始化
const getToastContainer = () => {
  if (!toastContainerInstance) {
    initToastContainer()
  }
  return toastContainerInstance
}

/**
 * 显示成功提示
 * @param {string} message - 提示消息
 * @param {number} duration - 显示时长（毫秒），默认 5000
 */
export function success(message, duration = 5000) {
  const container = getToastContainer()
  container.addToast(message, 'success', duration)
}

/**
 * 显示错误提示
 * @param {string} message - 提示消息
 * @param {number} duration - 显示时长（毫秒），默认 5000
 */
export function error(message, duration = 5000) {
  const container = getToastContainer()
  container.addToast(message, 'error', duration)
}

/**
 * 显示警告提示
 * @param {string} message - 提示消息
 * @param {number} duration - 显示时长（毫秒），默认 5000
 */
export function warning(message, duration = 5000) {
  const container = getToastContainer()
  container.addToast(message, 'warning', duration)
}

// 默认导出对象
export default {
  success,
  error,
  warning
}
