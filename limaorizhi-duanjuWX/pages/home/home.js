// pages/home/home.js — 首页（推荐 + 关注）
const { get, post } = require('../../utils/request')
const { API, fixUrl } = require('../../utils/config')
const { isLoggedIn } = require('../../utils/auth')
const icons = require('../../utils/icons')

Page({
  data: {
    activeTab: 0, // 0=推荐, 1=关注
    statusBarHeight: 20,
    navBarHeight: 64,
    homeNavHeight: 88, // 首页两行导航栏 = 44px*2
    // 推荐列表
    recommend: {
      list: [],
      page: 1,
      hasMore: true,
      loading: false,
    },
    // 关注列表
    following: {
      list: [],
      page: 1,
      hasMore: true,
      loading: false,
    },
    refreshing: false,
    // Android 图标
    icons: {
      search: icons.iconSearch,
      profile: icons.iconProfile,
      appLogo: icons.iconAppLogo,
    },
  },

  onLoad() {
    const app = getApp()
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
      navBarHeight: app.globalData.navBarHeight,
      homeNavHeight: (app.globalData.statusBarHeight || 20) + 88,
    })
    this.loadRecommend()
  },

  onShow() {
    // 设置自定义 tabBar 选中项
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 0 })
    }
    // 刷新用户头像
    const app = getApp()
    if (app.globalData.user) {
      this.setData({ userAvatar: fixUrl(app.globalData.user.avatar_url) })
    }
  },

  // ========== 数据加载 ==========

  loadRecommend() {
    const d = this.data.recommend
    if (d.loading || !d.hasMore) return
    this.setData({ 'recommend.loading': true })

    get(API.dramaRecommend, { page: d.page, size: 10 })
      .then((res) => {
        const list = (res.list || res || []).map(d => ({
          ...d,
          cover_url: fixUrl(d.cover_url),
        }))
        const total = res.total || list.length
        this.setData({
          'recommend.list': d.page === 1 ? list : d.list.concat(list),
          'recommend.hasMore': d.page * 10 < total,
          'recommend.page': d.page + 1,
          'recommend.loading': false,
          refreshing: false,
        })
      })
      .catch((err) => {
        console.error('loadRecommend error:', err)
        this.setData({ 'recommend.loading': false, refreshing: false })
      })
  },

  loadFollowing() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    const d = this.data.following
    if (d.loading || !d.hasMore) return
    this.setData({ 'following.loading': true })

    get(API.dramaFollowing, { page: d.page, size: 10 })
      .then((res) => {
        const list = (res.list || res || []).map(d => ({
          ...d,
          cover_url: fixUrl(d.cover_url),
        }))
        const total = res.total || list.length
        this.setData({
          'following.list': d.page === 1 ? list : d.list.concat(list),
          'following.hasMore': d.page * 10 < total,
          'following.page': d.page + 1,
          'following.loading': false,
        })
      })
      .catch((err) => {
        console.error('loadFollowing error:', err)
        this.setData({ 'following.loading': false })
      })
  },

  // ========== 交互 ==========

  onSwiperChange(e) {
    const idx = e.detail.current
    this.setData({ activeTab: idx })
    // 首次切到关注时加载数据
    if (idx === 1 && this.data.following.list.length === 0 && !this.data.following.loading) {
      this.loadFollowing()
    }
  },

  onTabTap(e) {
    const idx = e.currentTarget.dataset.index
    this.setData({ activeTab: idx })
    if (idx === 1 && this.data.following.list.length === 0 && !this.data.following.loading) {
      this.loadFollowing()
    }
  },

  onRefresh() {
    this.setData({ refreshing: true })
    if (this.data.activeTab === 0) {
      this.setData({ 'recommend.page': 1, 'recommend.hasMore': true })
      this.loadRecommend()
    } else {
      this.setData({ 'following.page': 1, 'following.hasMore': true })
      this.loadFollowing()
    }
  },

  onScrollToLower() {
    if (this.data.activeTab === 0) {
      this.loadRecommend()
    } else {
      this.loadFollowing()
    }
  },

  onAvatarTap() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
    } else {
      wx.navigateTo({ url: '/pages/profile/profile' })
    }
  },

  onDramaTap(e) {
    const drama = e.detail.drama
    wx.navigateTo({ url: `/pages/player/player?id=${drama.id}` })
  },

  onDramaLike(e) {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    const drama = e.detail.drama
    post(API.toggleLike, { drama_id: drama.id })
      .then((res) => {
        // 更新本地状态
        const tab = this.data.activeTab === 0 ? 'recommend' : 'following'
        const list = this.data[tab].list
        const idx = list.findIndex(d => d.id === drama.id)
        if (idx >= 0) {
          this.setData({
            [`${tab}.list[${idx}].is_liked`]: res.liked,
            [`${tab}.list[${idx}].like_count`]: res.liked ? (list[idx].like_count || 0) + 1 : Math.max(0, (list[idx].like_count || 0) - 1),
          })
        }
      })
      .catch(console.error)
  },

  onDramaCollect(e) {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    const drama = e.detail.drama
    post(API.toggleCollect, { drama_id: drama.id })
      .then((res) => {
        const tab = this.data.activeTab === 0 ? 'recommend' : 'following'
        const list = this.data[tab].list
        const idx = list.findIndex(d => d.id === drama.id)
        if (idx >= 0) {
          this.setData({
            [`${tab}.list[${idx}].is_collected`]: res.collected,
          })
        }
      })
      .catch(console.error)
  },

  onDramaShare(e) {
    // 微信小程序分享通过 onShareAppMessage
  },

  onShareAppMessage() {
    return {
      title: '短剧小程序',
      path: '/pages/home/home',
    }
  },
})

