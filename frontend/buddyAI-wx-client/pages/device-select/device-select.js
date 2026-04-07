Page({
  data: {
    isEmpty: false,
    devices: [
      { id: 1, name: 'Buddy AI - Living Room', signal: 95 },
      { id: 2, name: 'Buddy AI - Bedroom', signal: 82 },
      { id: 3, name: 'Buddy AI - Kitchen', signal: 78 }
    ],
    selectedDeviceId: null,
    showDeviceError: false
  },

  onLoad(options) {
    if (options.empty === 'true') {
      this.setData({
        isEmpty: true
      })
    }
  },

  selectDevice(e) {
    const device = e.currentTarget.dataset.device
    this.setData({
      selectedDeviceId: device.id
    })
    // 保存到全局数据
    getApp().globalData.selectedDevice = device
  },

  handleConnect() {
    if (!this.data.selectedDeviceId) {
      return
    }

    // 模拟连接过程，有20%概率失败
    const success = Math.random() > 0.2
    
    if (success) {
      // 连接成功，跳转到WiFi选择页面
      wx.navigateTo({
        url: '/pages/wifi-select/wifi-select'
      })
    } else {
      // 连接失败，显示错误
      this.setData({
        showDeviceError: true
      })
    }
  },

  handleDeviceRetry() {
    this.setData({
      showDeviceError: false
    })
    // 重新搜索设备
    wx.redirectTo({
      url: '/pages/device-search/device-search'
    })
  },

  handleErrorClose() {
    this.setData({
      showDeviceError: false
    })
  },

  handleRescan() {
    wx.redirectTo({
      url: '/pages/device-search/device-search'
    })
  }
})

