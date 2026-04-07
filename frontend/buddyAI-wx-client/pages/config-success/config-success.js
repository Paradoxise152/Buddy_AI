Page({
  data: {
    deviceName: 'Buddy AI - Living Room',
    networkName: 'Home WiFi 2.4G'
  },

  onLoad(options) {
    if (options.device) {
      this.setData({
        deviceName: decodeURIComponent(options.device)
      })
    }
    if (options.network) {
      this.setData({
        networkName: decodeURIComponent(options.network)
      })
    }
  },

  handleComplete() {
    // 返回首页
    wx.reLaunch({
      url: '/pages/network-config/network-config'
    })
  }
})

