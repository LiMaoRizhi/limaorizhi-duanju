// pages/vip/vip.js — VIP会员页
const { get, post } = require('../../utils/request')
const { API } = require('../../utils/config')
const { isLoggedIn } = require('../../utils/auth')
const icons = require('../../utils/icons')
const app = getApp()

Page({
  data: {
    statusBarHeight: 20,
    loading: true,
    isVip: false,
    vipExpireTime: '',
    diamondBalance: 0,
    plans: [],
    exchangeOptions: [
      { days: 1, diamond: 100, label: '1天' },
      { days: 7, diamond: 700, label: '7天' },
      { days: 30, diamond: 3000, label: '30天' },
    ],
    privileges: [
      '解锁全部付费短剧',
      '免广告观看',
      '高清画质',
      '优先看新剧',
    ],
    selectedPlanIndex: 0,
    purchasing: false,
    // Android 图标
    icons: {
      arrowBack: icons.iconArrowBack,
      diamond: icons.iconDiamond,
    },
  },

  onLoad() {
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
    })
    this.loadData()
  },

  loadData() {
    Promise.all([
      get(API.vipPlans),
      isLoggedIn() ? get(API.diamondBalance) : Promise.resolve({ diamonds: 0, vip_per_day: 100 }),
      isLoggedIn() ? get(API.userInfo) : Promise.resolve(null),
    ])
      .then(([plans, diamondRes, user]) => {
        // 根据后端返回的 vip_per_day 动态计算兑换价格
        const vipPerDay = diamondRes.vip_per_day || 100
        const exchangeOptions = [
          { days: 1, diamond: vipPerDay * 1, label: '1天' },
          { days: 7, diamond: vipPerDay * 7, label: '7天' },
          { days: 30, diamond: vipPerDay * 30, label: '30天' },
        ]
        this.setData({
          plans: plans || [],
          diamondBalance: diamondRes.diamonds || 0,
          exchangeOptions,
          isVip: user ? user.is_vip : false,
          vipExpireTime: user ? user.vip_expire_time || '' : '',
          loading: false,
        })
      })
      .catch((err) => {
        console.error('loadData error:', err)
        this.setData({ loading: false })
      })
  },

  // 选择套餐
  onSelectPlan(e) {
    this.setData({ selectedPlanIndex: e.currentTarget.dataset.index })
  },

  // 微信支付购买套餐
  onPurchasePlan() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    const plan = this.data.plans[this.data.selectedPlanIndex]
    if (!plan) return
    if (this.data.purchasing) return

    this.setData({ purchasing: true })
    post(API.createOrder, {
      subject_type: 'vip',
      subject_id: plan.id,
      pay_method: 'wechat',
    })
      .then((res) => {
        if (res.wx_pay_params) {
          wx.requestPayment({
            ...res.wx_pay_params,
            success: () => {
              this.pollOrderStatus(res.order_no)
            },
            fail: () => {
              this.setData({ purchasing: false })
              wx.showToast({ title: '支付已取消', icon: 'none' })
            },
          })
        } else {
          this.setData({ purchasing: false })
          wx.showToast({ title: '请使用微信支付', icon: 'none' })
        }
      })
      .catch((err) => {
        this.setData({ purchasing: false })
        wx.showToast({ title: err.message || '下单失败', icon: 'none' })
      })
  },

  // 轮询订单状态
  pollOrderStatus(orderNo) {
    wx.showLoading({ title: '支付确认中...' })
    let count = 0
    const timer = setInterval(() => {
      count++
      if (count > 20) {
        clearInterval(timer)
        wx.hideLoading()
        this.setData({ purchasing: false })
        wx.showToast({ title: '支付确认超时', icon: 'none' })
        return
      }
      get(`${API.orderStatus}/${orderNo}`)
        .then((res) => {
          if (res.status === 1) {
            clearInterval(timer)
            wx.hideLoading()
            this.setData({ purchasing: false })
            wx.showToast({ title: '开通成功', icon: 'success' })
            this.loadData()
          }
        })
        .catch(console.error)
    }, 2000)
  },

  // 钻石兑换VIP
  onExchangeVip(e) {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    const days = e.currentTarget.dataset.days
    const diamond = e.currentTarget.dataset.diamond
    if (this.data.diamondBalance < diamond) {
      wx.showToast({ title: '钻石不足', icon: 'none' })
      return
    }
    wx.showModal({
      title: '钻石兑换',
      content: `确认使用${diamond}钻石兑换${days}天VIP？`,
      success: (res) => {
        if (res.confirm) {
          wx.showLoading({ title: '兑换中...' })
          post(API.exchangeVip, { days })
            .then(() => {
              wx.hideLoading()
              wx.showToast({ title: '兑换成功', icon: 'success' })
              this.loadData()
            })
            .catch((err) => {
              wx.hideLoading()
              wx.showToast({ title: err.message || '兑换失败', icon: 'none' })
            })
        }
      },
    })
  },

  onBack() {
    wx.navigateBack()
  },

  // 跳转签到页
  onGoCheckIn() {
    wx.switchTab({ url: '/pages/more/more' })
  },
})
