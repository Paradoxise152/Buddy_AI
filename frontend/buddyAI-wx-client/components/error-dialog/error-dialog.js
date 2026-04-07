Component({
  properties: {
    title: {
      type: String,
      value: '连接失败'
    },
    message: {
      type: String,
      value: ''
    }
  },

  methods: {
    handleClose() {
      this.triggerEvent('close')
    },

    handleRetry() {
      this.triggerEvent('retry')
    },

    handleOverlayTap() {
      this.handleClose()
    },

    stopPropagation() {
      // 阻止事件冒泡
    }
  }
})

