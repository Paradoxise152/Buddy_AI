Page({
  data: {
    networkName: '',
    password: '',
    showPassword: false,
    showError: false,
    errorTitle: '连接失败',
    errorMessage: ''
  },

  onLoad(options) {
    if (options.network) {
      this.setData({
        networkName: decodeURIComponent(options.network)
      })
    }
  },

  onPasswordInput(e) {
    this.setData({
      password: e.detail.value
    })
  },

  togglePassword() {
    this.setData({
      showPassword: !this.data.showPassword
    })
  },

  handleConnect() {
    if (!this.data.password) {
      return
    }

    // 模拟连接过程，有30%概率失败
    const success = Math.random() > 0.3

    if (success) {
      // 连接成功，跳转到配置页面
      wx.redirectTo({
        url: '/pages/configuring/configuring'
      })
    } else {
      // 连接失败，显示错误
      this.setData({
        errorMessage: 'WiFi密码错误或网络连接失败,请检查密码后重试。',
        showError: true
      })
    }
  },

  handleRetry() {
    this.setData({
      showError: false,
      password: ''
    })
  },

  handleErrorClose() {
    this.setData({
      showError: false
    })
  }
})

