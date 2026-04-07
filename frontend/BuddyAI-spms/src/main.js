import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './style.css'

// 初始化应用
const app = createApp(App)
app.use(router)
app.mount('#app')

// Toast 容器会在第一次调用 toast.success() 或 toast.error() 时自动初始化

