Page({
  data: {},
  searchTimer: null,

  onLoad(options) {
    console.log('设备搜索页面加载')
    this.startSearch()
  },

  onUnload() {
    if (this.searchTimer) {
      clearTimeout(this.searchTimer)
    }
  },

  startSearch() {
    // 模拟搜索设备，3秒后跳转到设备选择页面
    this.searchTimer = setTimeout(() => {
      // 模拟搜索结果：有设备或无设备
      const hasDevices = Math.random() > 0.3 // 70%概率有设备
      
      if (hasDevices) {
        wx.redirectTo({
          url: '/pages/device-select/device-select'
        })
      } else {
        wx.redirectTo({
          url: '/pages/device-select/device-select?empty=true'
        })
      }
    }, 3000)
  }
})

