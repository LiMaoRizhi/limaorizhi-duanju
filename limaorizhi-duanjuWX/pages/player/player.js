// pages/player/player.js — 视频播放器页
const { get, post } = require('../../utils/request')
const { API, fixUrl } = require('../../utils/config')
const { isLoggedIn } = require('../../utils/auth')
const icons = require('../../utils/icons')

Page({
  data: {
    dramaId: 0,
    drama: null,
    episodes: [],
    currentIndex: 0,
    isVip: false,
    isUnlocked: false,
    isLiked: false,
    isCollected: false,
    loading: true,
    statusBarHeight: 20,
    showLockMask: false,
    currentVideoUrl: '',
    // Android 图标
    icons: {
      like: icons.iconLike,
      likeActive: icons.iconLikeActive,
      collect: icons.iconBookmark,
      collectActive: icons.iconBookmarkActive,
      share: icons.iconShare,
      lock: icons.iconLock,
      diamond: icons.iconDiamond,
      vip: icons.iconVip,
      arrowBack: icons.iconArrowBack,
    },
  },

  _videoCtx: null,
  _playPositions: {}, // 记录各集播放位置

  onLoad(options) {
    const app = getApp()
    this.setData({
      dramaId: Number(options.id) || 0,
      statusBarHeight: app.globalData.statusBarHeight,
    })
    this.loadDrama()
  },

  onUnload() {
    this.saveHistory()
  },

  onHide() {
    this.saveHistory()
  },

  // ========== 数据加载 ==========

  loadDrama() {
    get(`${API.dramaDetail}/${this.data.dramaId}`)
      .then((drama) => {
        // 修复封面等相对路径
        if (drama.cover_url) drama.cover_url = fixUrl(drama.cover_url)
        this.setData({
          drama,
          isLiked: drama.is_liked,
          isCollected: drama.is_collected,
          isUnlocked: drama.is_unlocked,
        })
        this.loadEpisodes()
        this.loadHistory()
      })
      .catch((err) => {
        console.error('loadDrama error:', err)
        this.setData({ loading: false })
        wx.showToast({ title: '加载失败', icon: 'none' })
      })
  },

  loadEpisodes() {
    get(`${API.dramaEpisodes}/${this.data.dramaId}/episodes`)
      .then((episodes) => {
        // 修复视频 URL 相对路径
        episodes = (episodes || []).map(ep => ({
          ...ep,
          video_url: fixUrl(ep.video_url),
          cover_url: fixUrl(ep.cover_url),
        }))
        this.setData({
          episodes: episodes,
          loading: false,
        })
        // 设置初始视频
        if (episodes && episodes.length > 0) {
          this.setData({ currentVideoUrl: episodes[0].video_url })
        }
        this.recordPlay()
      })
      .catch((err) => {
        console.error('loadEpisodes error:', err)
        this.setData({ loading: false })
      })
  },

  loadHistory() {
    if (!isLoggedIn()) return
    get(`${API.historyByDrama}/${this.data.dramaId}`)
      .then((history) => {
        if (history && history.episode_id) {
          // 找到对应集数
          const idx = this.data.episodes.findIndex(e => e.id === history.episode_id)
          if (idx >= 0) {
            this.setData({ currentIndex: idx, currentVideoUrl: this.data.episodes[idx].video_url })
            this._playPositions[idx] = history.play_position || 0
          }
        }
      })
      .catch(console.error)
  },

  // ========== 播放控制 ==========

  onSwiperChange(e) {
    const idx = e.detail.current
    const prev = this.data.currentIndex
    // 保存上一集播放位置
    if (this._videoCtx) {
      // 暂停旧视频
    }
    this.setData({
      currentIndex: idx,
      currentVideoUrl: this.data.episodes[idx] ? this.data.episodes[idx].video_url : '',
    })
    this.saveHistory()
    this.checkLockStatus()
    this.recordPlay()
  },

  onVideoPlay() {
    // 跳转到上次播放位置
    const idx = this.data.currentIndex
    if (this._playPositions[idx] && this._videoCtx) {
      // this._videoCtx.seek(this._playPositions[idx] / 1000)
    }
  },

  onVideoTimeUpdate(e) {
    const idx = this.data.currentIndex
    this._playPositions[idx] = (e.detail.currentTime || 0) * 1000
  },

  onVideoPause() {
    this.saveHistory()
  },

  // ========== 付费校验 ==========

  checkLockStatus() {
    const ep = this.data.episodes[this.data.currentIndex]
    if (!ep) return
    const drama = this.data.drama
    const locked = drama && drama.is_free === 0 && !this.data.isUnlocked && !this.data.isVip && ep.is_free === 0
    this.setData({ showLockMask: locked })
  },

  // ========== 互动 ==========

  onLike() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    post(API.toggleLike, { drama_id: this.data.dramaId })
      .then((res) => {
        this.setData({ isLiked: res.liked })
      })
      .catch((err) => wx.showToast({ title: err.message, icon: 'none' }))
  },

  onCollect() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    post(API.toggleCollect, { drama_id: this.data.dramaId })
      .then((res) => {
        this.setData({ isCollected: res.collected })
      })
      .catch((err) => wx.showToast({ title: err.message, icon: 'none' }))
  },

  onShareAppMessage() {
    const drama = this.data.drama
    return {
      title: drama ? drama.title : '短剧',
      path: `/pages/player/player?id=${this.data.dramaId}`,
    }
  },

  // ========== 保存历史 ==========

  saveHistory() {
    if (!isLoggedIn()) return
    const ep = this.data.episodes[this.data.currentIndex]
    if (!ep) return
    post(API.saveHistory, {
      drama_id: this.data.dramaId,
      episode_id: ep.id,
      play_position: this._playPositions[this.data.currentIndex] || 0,
    }).catch(console.error)
  },

  recordPlay() {
    const ep = this.data.episodes[this.data.currentIndex]
    if (!ep) return
    post(`${API.recordPlay}/${this.data.dramaId}/play`, {
      drama_id: this.data.dramaId,
      episode_id: ep.id,
      play_position: this._playPositions[this.data.currentIndex] || 0,
    }).catch(console.error)
  },

  // ========== 解锁 ==========

  onUnlockWithPay() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    // 创建微信支付订单
    post(API.createOrder, {
      subject_type: 'drama',
      subject_id: this.data.dramaId,
      pay_method: 'wechat',
    })
      .then((res) => {
        if (res.wx_pay_params) {
          // 调起微信支付
          wx.requestPayment({
            ...res.wx_pay_params,
            success: () => {
              this.pollOrderStatus(res.order_no)
            },
            fail: () => {
              wx.showToast({ title: '支付已取消', icon: 'none' })
            },
          })
        } else {
          // 支付宝（小程序不支持，提示用微信支付）
          wx.showToast({ title: '请使用微信支付', icon: 'none' })
        }
      })
      .catch((err) => wx.showToast({ title: err.message, icon: 'none' }))
  },

  pollOrderStatus(orderNo) {
    wx.showLoading({ title: '支付确认中...' })
    let count = 0
    const timer = setInterval(() => {
      count++
      if (count > 20) {
        clearInterval(timer)
        wx.hideLoading()
        wx.showToast({ title: '支付确认超时，请稍后查看', icon: 'none' })
        return
      }
      get(`${API.orderStatus}/${orderNo}`)
        .then((res) => {
          if (res.status === 1) {
            clearInterval(timer)
            wx.hideLoading()
            wx.showToast({ title: '解锁成功', icon: 'success' })
            this.setData({ isUnlocked: true, showLockMask: false })
            this.loadEpisodes()
          }
        })
        .catch(console.error)
    }, 2000)
  },

  onUnlockWithDiamond() {
    if (!isLoggedIn()) {
      wx.navigateTo({ url: '/pages/login/login' })
      return
    }
    wx.showModal({
      title: '钻石解锁',
      content: '确认使用钻石解锁本剧？',
      success: (res) => {
        if (res.confirm) {
          post(API.exchangeDrama, { drama_id: this.data.dramaId })
            .then(() => {
              wx.showToast({ title: '解锁成功', icon: 'success' })
              this.setData({ isUnlocked: true, showLockMask: false })
              this.loadEpisodes()
            })
            .catch((err) => wx.showToast({ title: err.message, icon: 'none' }))
        }
      },
    })
  },

  onGoVip() {
    wx.navigateTo({ url: '/pages/vip/vip' })
  },

  onBack() {
    this.saveHistory()
    wx.navigateBack()
  },
})
