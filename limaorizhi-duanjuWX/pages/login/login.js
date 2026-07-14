// pages/login/login.js — 微信手机号登录页
const icons = require('../../utils/icons')
const app = getApp()

Page({
  data: {
    loading: false,
    statusBarHeight: 20,
    checkedPrivacy: false,
    icons: {
      appLogo: icons.iconAppLogo,
      checkmark: icons.iconCheckmark,
    },
  },

  onLoad() {
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
    })
  },

  // 切换隐私协议勾选
  onTogglePrivacy() {
    this.setData({ checkedPrivacy: !this.data.checkedPrivacy })
  },

  // 微信手机号登录
  onGetPhoneNumber(e) {
    if (!this.data.checkedPrivacy) {
      wx.showToast({ title: '请先同意用户协议和隐私政策', icon: 'none' })
      return
    }
    if (e.detail.errMsg !== 'getPhoneNumber:ok') {
      wx.showToast({ title: '已取消授权', icon: 'none' })
      return
    }
    const phoneCode = e.detail.code
    if (!phoneCode) {
      wx.showToast({ title: '获取手机号失败', icon: 'none' })
      return
    }

    this.setData({ loading: true })

    // Step 1: wx.login 获取 code
    wx.login({
      success: (loginRes) => {
        if (!loginRes.code) {
          this.setData({ loading: false })
          wx.showToast({ title: '微信登录失败', icon: 'none' })
          return
        }

        // Step 2: 调用后端完成登录
        app
          .loginWithPhone(loginRes.code, phoneCode)
          .then(() => {
            this.setData({ loading: false })
            wx.showToast({ title: '登录成功', icon: 'success' })
            // 登录成功后返回或跳转首页
            setTimeout(() => {
              const pages = getCurrentPages()
              if (pages.length > 1) {
                wx.navigateBack()
              } else {
                wx.switchTab({ url: '/pages/home/home' })
              }
            }, 500)
          })
          .catch((err) => {
            this.setData({ loading: false })
            wx.showToast({ title: err.message || '登录失败', icon: 'none' })
          })
      },
      fail: () => {
        this.setData({ loading: false })
        wx.showToast({ title: '微信登录失败', icon: 'none' })
      },
    })
  },

  // 跳过登录（游客模式）
  onSkip() {
    wx.switchTab({ url: '/pages/home/home' })
  },

  // 查看协议
  onUserProtocol() {
    wx.showModal({
      title: '用户协议',
      content: '欢迎使用短剧小程序。使用本服务即表示您同意我们的用户协议和隐私政策。',
      showCancel: false,
    })
  },

  onPrivacyPolicy() {
    wx.showModal({
      title: '隐私政策',
      content: '我们重视您的隐私。我们仅收集必要的手机号用于账号注册和登录，不会用于其他用途。',
      showCancel: false,
    })
  },
})
