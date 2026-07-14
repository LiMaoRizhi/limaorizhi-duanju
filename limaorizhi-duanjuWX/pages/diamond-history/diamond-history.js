// pages/diamond-history/diamond-history.js — 钻石记录页
const { get } = require('../../utils/request')
const { API } = require('../../utils/config')
const icons = require('../../utils/icons')
const app = getApp()

const TYPE_CONFIG = {
  recharge: { icon: icons.iconDiamond, label: '充值', color: '#00ba7c' },
  consume: { icon: icons.iconClose, label: '消费', color: '#f91880' },
  vip: { icon: icons.iconVip, label: '兑换VIP', color: '#f4a017' },
  drama: { icon: icons.iconPlay, label: '兑换短剧', color: '#f4a017' },
  checkin: { icon: icons.iconMoreCheckin, label: '签到奖励', color: '#1d9bf0' },
  admin: { icon: icons.iconSettings, label: '管理员调整', color: '#536471' },
}

Page({
  data: {
    statusBarHeight: 20,
    records: [],
    loading: true,
    refreshing: false,
    page: 1,
    hasMore: true,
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
    this.loadRecords(true)
  },

  loadRecords(reset) {
    if (reset) {
      this.setData({ page: 1, records: [], hasMore: true })
    }
    const page = reset ? 1 : this.data.page
    get(`${API.diamondHistory}?page=${page}&size=20`)
      .then((res) => {
        let list = res.list || res.records || res || []
        // 添加类型显示信息
        list = list.map((item) => {
          const cfg = TYPE_CONFIG[item.type] || { icon: icons.iconDiamond, label: '变动', color: '#536471' }
          return {
            ...item,
            typeIcon: cfg.icon,
            typeLabel: cfg.label,
            typeColor: cfg.color,
            amountText: (item.amount > 0 ? '+' : '') + item.amount,
          }
        })
        const newRecords = reset ? list : [...this.data.records, ...list]
        this.setData({
          records: newRecords,
          loading: false,
          refreshing: false,
          page: page + 1,
          hasMore: list.length >= 20,
        })
      })
      .catch((err) => {
        console.error('loadRecords error:', err)
        this.setData({ loading: false, refreshing: false })
      })
  },

  onRefresh() {
    this.setData({ refreshing: true })
    this.loadRecords(true)
  },

  onLoadMore() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadRecords(false)
    }
  },

  getTypeConfig(type) {
    return TYPE_CONFIG[type] || { icon: icons.iconDiamond, label: '变动', color: '#536471' }
  },

  onBack() {
    wx.navigateBack()
  },
})
