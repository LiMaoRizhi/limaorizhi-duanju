// components/blur-bar/blur-bar.js
Component({
  properties: {
    mode: {
      type: String,
      value: 'top', // top / bottom
    },
    height: {
      type: String,
      value: '', // 自定义高度，默认由 mode 决定
    },
    statusBar: {
      type: Boolean,
      value: true, // top 模式下是否包含状态栏高度
    },
  },

  data: {
    statusBarHeight: 0,
    barHeight: '',
  },

  lifetimes: {
    attached() {
      const app = getApp()
      const sbh = (app && app.globalData.statusBarHeight) || 20
      let barHeight = this.data.height
      if (!barHeight) {
        if (this.data.mode === 'top') {
          barHeight = (this.data.statusBar ? sbh : 0) + 44
        } else {
          barHeight = 48
        }
        barHeight = barHeight + 'px'
      }
      this.setData({
        statusBarHeight: sbh,
        barHeight,
      })
    },
  },
})
