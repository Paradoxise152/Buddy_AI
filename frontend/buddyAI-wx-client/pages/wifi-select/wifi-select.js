Page({
  data: {
    networks: [
      { id: 1, name: 'Home WiFi 5G', security: '安全' },
      { id: 2, name: 'Home WiFi 2.4G', security: '安全' },
      { id: 3, name: 'Guest Network', security: '开放' },
      { id: 4, name: 'Office WiFi', security: '安全' }
    ],
    selectedNetworkId: null
  },

  onLoad(options) {
    console.log('WiFi选择页面加载')
  },

  selectNetwork(e) {
    const network = e.currentTarget.dataset.network
    this.setData({
      selectedNetworkId: network.id
    })
    // 保存到全局数据
    getApp().globalData.selectedNetwork = network
  },

  handleConfirm() {
    if (!this.data.selectedNetworkId) {
      return
    }

    const selectedNetwork = this.data.networks.find(n => n.id === this.data.selectedNetworkId)
    
    // 跳转到密码输入页面
    wx.navigateTo({
      url: `/pages/wifi-password/wifi-password?network=${encodeURIComponent(selectedNetwork.name)}`
    })
  }
})

