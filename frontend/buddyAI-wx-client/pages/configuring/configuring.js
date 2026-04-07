Page({
  data: {},
  configTimer: null,

  onLoad(options) {
    console.log('配置中页面加载')
    this.startConfiguring()
  },

  onUnload() {
    if (this.configTimer) {
      clearTimeout(this.configTimer)
    }
  },

  startConfiguring() {
    // 模拟配置过程，3-5秒后跳转到成功页面
    const delay = 3000 + Math.random() * 2000
    const app = getApp()
    const deviceName = app.globalData.selectedDevice?.name || 'Buddy AI - Living Room'
    const networkName = app.globalData.selectedNetwork?.name || 'Home WiFi 2.4G'

    this.configTimer = setTimeout(() => {
      wx.redirectTo({
        url: `/pages/config-success/config-success?device=${encodeURIComponent(deviceName)}&network=${encodeURIComponent(networkName)}`
      })
    }, delay)
  }
})

