// pages/profile/profile.js — 个人中心
const { get, post } = require('../../utils/request')
const { API, fixUrl } = require('../../utils/config')
const { isLoggedIn, getUser, clearAuth } = require('../../utils/auth')
const icons = require('../../utils/icons')
const app = getApp()

Page({
  data: {
    user: null,
    diamondBalance: 0,
    isVip: false,
    vipExpireTime: '',
    statusBarHeight: 20,
    loading: true,
    cacheSize: '0KB',
    // Android 图标
    icons: {
      arrowBack: icons.iconArrowBack,
      camera: icons.iconCamera,
      vip: icons.iconVip,
      diamond: icons.iconDiamond,
      history: icons.iconHistory,
      bookmark: icons.iconBookmark,
      like: icons.iconLike,
      paid: icons.iconLock,
      appeal: icons.iconInfo,
      cache: icons.iconCache,
      about: icons.iconInfo,
      chevronRight: icons.iconChevronRight,
      logout: icons.iconLogout,
    },
  },

  onLoad() {
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
    })
  },

  onShow() {
    if (isLoggedIn()) {
      this.loadUserInfo()
      this.loadDiamondBalance()
    } else {
      this.setData({ loading: false })
    }
    this.loadCacheSize()
  },

  // ========== 数据加载 ==========

  loadUserInfo() {
    get(API.userInfo)
      .then((user) => {
        // 修复头像相对路径
        if (user.avatar_url) user.avatar_url = fixUrl(user.avatar_url)
        this.setData({
          user,
          isVip: user.is_vip || false,
          vipExpireTime: user.vip_expire_time || '',
          loading: false,
        })
        // 同步到 globalData
        app.globalData.user = user
      })
      .catch((err) => {
        console.error('loadUserInfo error:', err)
        this.setData({ loading: false })
      })
  },

  loadDiamondBalance() {
    get(API.diamondBalance)
      .then((res) => {
        this.setData({ diamondBalance: res.diamonds || 0 })
      })
      .catch(console.error)
  },

  loadCacheSize() {
    try {
      const info = wx.getStorageInfoSync()
      const sizeKB = Math.round(info.currentSize || 0)
      this.setData({ cacheSize: sizeKB < 1024 ? `${sizeKB}KB` : `${(sizeKB / 1024).toFixed(1)}MB` })
    } catch (e) {
      this.setData({ cacheSize: '0KB' })
    }
  },

  // ========== 页面跳转 ==========

  onBack() {
    wx.navigateBack()
  },

  onEditProfile() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    wx.navigateTo({ url: '/pages/edit-profile/edit-profile' })
  },

  onGoVip() {
    wx.navigateTo({ url: '/pages/vip/vip' })
  },

  onGoDiamondHistory() {
    wx.navigateTo({ url: '/pages/diamond-history/diamond-history' })
  },

  onGoHistory() {
    wx.navigateTo({ url: '/pages/drama-list/drama-list?type=history' })
  },

  onGoCollects() {
    wx.navigateTo({ url: '/pages/drama-list/drama-list?type=collects' })
  },

  onGoLikes() {
    wx.navigateTo({ url: '/pages/drama-list/drama-list?type=likes' })
  },

  onGoPaid() {
    wx.navigateTo({ url: '/pages/drama-list/drama-list?type=paid' })
  },

  onGoAppeal() {
    wx.navigateTo({ url: '/pages/appeal/appeal' })
  },

  // ========== 设置操作 ==========

  onClearCache() {
    wx.showModal({
      title: '清除缓存',
      content: '确定要清除本地缓存吗？',
      success: (res) => {
        if (res.confirm) {
          // 保留登录信息
          const token = wx.getStorageSync('token')
          const user = wx.getStorageSync('user')
          wx.clearStorageSync()
          if (token) wx.setStorageSync('token', token)
          if (user) wx.setStorageSync('user', user)
          this.loadCacheSize()
          wx.showToast({ title: '清除成功', icon: 'success' })
        }
      },
    })
  },

  onAbout() {
    wx.showModal({
      title: '关于',
      content: '短剧小程序 v1.0.0\n提供海量短剧在线观看服务。',
      showCancel: false,
    })
  },

  onLogout() {
    wx.showModal({
      title: '退出登录',
      content: '确定要退出登录吗？',
      success: (res) => {
        if (res.confirm) {
          clearAuth()
          app.globalData.token = ''
          app.globalData.user = null
          wx.showToast({ title: '已退出登录', icon: 'success' })
          setTimeout(() => {
            wx.switchTab({ url: '/pages/home/home' })
          }, 500)
        }
      },
    })
  },
})
