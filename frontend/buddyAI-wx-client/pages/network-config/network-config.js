Page({
  data: {},

  onLoad(options) {
    console.log('配网首页加载')
  },

  handleSearch() {
    wx.navigateTo({
      url: '/pages/device-search/device-search'
    })
  }
})

