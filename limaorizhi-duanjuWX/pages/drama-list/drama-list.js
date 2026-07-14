// pages/drama-list/drama-list.js — 短剧列表页
const { get } = require('../../utils/request')
const { API, fixUrl } = require('../../utils/config')
const { formatCount, formatPlayPosition } = require('../../utils/format')
const icons = require('../../utils/icons')
const app = getApp()

const TYPE_MAP = {
  likes: { title: '我的点赞', api: API.likes },
  collects: { title: '我的收藏', api: API.collects },
  history: { title: '观看历史', api: API.history },
  paid: { title: '付费短剧', api: API.paidDramas },
}

Page({
  data: {
    statusBarHeight: 20,
    type: 'likes',
    title: '短剧列表',
    dramas: [],
    loading: true,
    refreshing: false,
    page: 1,
    hasMore: true,
    // Android 图标
    icons: {
      arrowBack: icons.iconArrowBack,
    },
  },

  onLoad(options) {
    const type = options.type || 'likes'
    const config = TYPE_MAP[type] || TYPE_MAP.likes
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
      type,
      title: config.title,
    })
    wx.setNavigationBarTitle({ title: config.title })
    this.loadDramas(true)
  },

  loadDramas(reset) {
    if (reset) {
      this.setData({ page: 1, dramas: [], hasMore: true })
    }
    const page = reset ? 1 : this.data.page
    const config = TYPE_MAP[this.data.type]
    const url = `${config.api}?page=${page}&size=20`

    get(url)
      .then((res) => {
        let list = res.list || res.records || res || []
        // 格式化数据
        list = list.map((item) => {
          const drama = item.drama || item
          return {
            id: drama.id,
            title: drama.title,
            cover_url: fixUrl(drama.cover_url),
            episode_count: drama.total_episodes || 0,
            play_count: formatCount(drama.play_count || 0),
            tags: drama.tags || [],
            is_free: drama.is_free,
            status: drama.status,
            // 历史记录额外信息
            play_position: item.play_position ? formatPlayPosition(item.play_position) : '',
            play_percent: item.play_position && drama.duration ? Math.min(100, (item.play_position / (drama.duration * 1000)) * 100) : 0,
            last_watched: item.updated_at || '',
          }
        })
        const newDramas = reset ? list : [...this.data.dramas, ...list]
        this.setData({
          dramas: newDramas,
          loading: false,
          refreshing: false,
          page: page + 1,
          hasMore: list.length >= 20,
        })
      })
      .catch((err) => {
        console.error('loadDramas error:', err)
        this.setData({ loading: false, refreshing: false })
      })
  },

  onRefresh() {
    this.setData({ refreshing: true })
    this.loadDramas(true)
  },

  onLoadMore() {
    if (this.data.hasMore && !this.data.loading) {
      this.loadDramas(false)
    }
  },

  onDramaTap(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({ url: `/pages/player/player?id=${id}` })
  },

  onBack() {
    wx.navigateBack()
  },
})
