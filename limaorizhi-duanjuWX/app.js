// app.js — 全局逻辑
const { getToken, setToken, getUser, setUser, clearAuth } = require('./utils/auth')
const { fixUrl } = require('./utils/config')

App({
  globalData: {
    baseUrl: 'http://localhost:8080',
    token: '',
    user: null,
    statusBarHeight: 0,
    navBarHeight: 0,
  },

  onLaunch() {
    // 获取系统信息（状态栏高度等）
    try {
      const sysInfo = wx.getWindowInfo()
      this.globalData.statusBarHeight = sysInfo.statusBarHeight || 20
      // 自定义导航栏高度 = 状态栏 + 44px（标准导航栏内容区）
      this.globalData.navBarHeight = (sysInfo.statusBarHeight || 20) + 44
    } catch (e) {
      this.globalData.statusBarHeight = 20
      this.globalData.navBarHeight = 64
    }

    // 恢复登录状态
    const token = getToken()
    const user = getUser()
    if (token) {
      this.globalData.token = token
      // 修复头像相对路径
      if (user && user.avatar_url) {
        user.avatar_url = fixUrl(user.avatar_url)
      }
      this.globalData.user = user
    }
  },

  /**
   * 微信手机号登录
   * @param {string} code - wx.login() 返回的 code
   * @param {string} phoneCode - getPhoneNumber 回调返回的 code
   * @returns {Promise<object>} 登录结果 { token, user }
   */
  loginWithPhone(code, phoneCode) {
    return new Promise((resolve, reject) => {
      wx.request({
        url: this.globalData.baseUrl + '/api/auth/wx-login',
        method: 'POST',
        data: { code, phone_code: phoneCode },
        header: { 'Content-Type': 'application/json' },
        success: (res) => {
          if (res.statusCode === 200 && res.data && res.data.code === 200) {
            const data = res.data.data
            // 修复头像相对路径
            if (data.user && data.user.avatar_url) {
              data.user.avatar_url = fixUrl(data.user.avatar_url)
            }
            // 保存 token 和 user
            setToken(data.token)
            setUser(data.user)
            this.globalData.token = data.token
            this.globalData.user = data.user
            resolve(data)
          } else {
            reject(new Error((res.data && res.data.message) || '登录失败'))
          }
        },
        fail: (err) => {
          reject(new Error('网络错误，请稍后重试'))
        },
      })
    })
  },

  /**
   * 检查登录状态，未登录则跳转登录页
   * @returns {boolean} 是否已登录
   */
  checkLogin() {
    if (this.globalData.token) {
      return true
    }
    wx.navigateTo({ url: '/pages/login/login' })
    return false
  },

  /**
   * 退出登录
   */
  logout() {
    clearAuth()
    this.globalData.token = ''
    this.globalData.user = null
    wx.switchTab({ url: '/pages/home/home' })
  },
})
