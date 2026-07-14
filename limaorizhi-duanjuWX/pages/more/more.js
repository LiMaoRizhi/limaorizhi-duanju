// pages/more/more.js — 更多页
const { get, post } = require('../../utils/request')
const { API } = require('../../utils/config')
const { isLoggedIn } = require('../../utils/auth')
const icons = require('../../utils/icons')

Page({
  data: {
    statusBarHeight: 20,
    navBarHeight: 64,
    checkInStatus: null,
    showCheckInResult: false,
    checkInResult: null,
    // Android 图标
    icons: {
      like: icons.iconMoreLike,
      collect: icons.iconMoreBookmark,
      history: icons.iconMoreHistory,
      vip: icons.iconMoreVip,
      paid: icons.iconMoreLock,
      checkin: icons.iconCheckIn,
      diamond: icons.iconDiamond,
    },
  },

  onLoad() {
    const app = getApp()
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
      navBarHeight: app.globalData.navBarHeight,
    })
  },

  onShow() {
    // 设置自定义 tabBar 选中项
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 2 })
    }
    if (isLoggedIn()) {
      this.loadCheckInStatus()
    }
  },

  // ========== 签到 ==========

  loadCheckInStatus() {
    get(API.checkInStatus)
      .then((res) => {
        this.setData({ checkInStatus: res })
      })
      .catch(console.error)
  },

  onCheckIn() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    post(API.checkIn)
      .then((res) => {
        this.setData({
          showCheckInResult: true,
          checkInResult: res,
        })
        this.loadCheckInStatus()
      })
      .catch((err) => {
        wx.showToast({ title: err.message || '签到失败', icon: 'none' })
      })
  },

  onCloseCheckInResult() {
    this.setData({ showCheckInResult: false })
  },

  // ========== 功能入口 ==========

  onNavTo(e) {
    const url = e.currentTarget.dataset.url
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    wx.navigateTo({ url })
  },

  onShareAppMessage() {
    return { title: '短剧', path: '/pages/home/home' }
  },
})
