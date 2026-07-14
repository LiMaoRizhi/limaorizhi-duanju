// pages/category/category.js — 分类页
const { get } = require('../../utils/request')
const { API, fixUrl } = require('../../utils/config')
const icons = require('../../utils/icons')

Page({
  data: {
    statusBarHeight: 20,
    navBarHeight: 64,
    categories: [],
    activeCategory: 0, // 选中的分类 ID, 0=全部
    searchMode: false,
    searchText: '',
    list: [],
    page: 1,
    hasMore: true,
    loading: false,
    refreshing: false,
    // Android 图标
    icons: {
      search: icons.iconSearch,
      arrowBack: icons.iconArrowBack,
      close: icons.iconClose,
    },
  },

  onLoad() {
    const app = getApp()
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
      navBarHeight: app.globalData.navBarHeight,
    })
    this.loadCategories()
    this.loadDramas()
  },

  // ========== 分类 ==========

  loadCategories() {
    get(API.categories)
      .then((res) => {
        const cats = [{ id: 0, name: '全部' }].concat(res || [])
        this.setData({ categories: cats })
      })
      .catch(console.error)
  },

  onCategoryTap(e) {
    const id = e.currentTarget.dataset.id
    this.setData({
      activeCategory: id,
      list: [],
      page: 1,
      hasMore: true,
    })
    this.loadDramas()
  },

  // ========== 搜索 ==========

  onShow() {
    // 设置自定义 tabBar 选中项
    if (typeof this.getTabBar === 'function' && this.getTabBar()) {
      this.getTabBar().setData({ selected: 1 })
    }
  },

  onSearchTap() {
    this.setData({ searchMode: true })
  },

  onSearchInput(e) {
    this.setData({ searchText: e.detail.value })
  },

  onSearchConfirm() {
    this.setData({
      list: [],
      page: 1,
      hasMore: true,
    })
    this.loadDramas()
  },

  onSearchClear() {
    this.setData({ searchText: '' })
  },

  onSearchBack() {
    this.setData({
      searchMode: false,
      searchText: '',
      list: [],
      page: 1,
      hasMore: true,
    })
    this.loadDramas()
  },

  // ========== 短剧列表 ==========

  loadDramas() {
    if (this.data.loading || !this.data.hasMore) return
    this.setData({ loading: true })

    const params = {
      page: this.data.page,
      size: 20,
    }
    if (this.data.activeCategory > 0) {
      params.category_id = this.data.activeCategory
    }
    if (this.data.searchText) {
      params.title = this.data.searchText
    }

    get(API.dramas, params)
      .then((res) => {
        const list = (res.list || res || []).map(d => ({
          ...d,
          cover_url: fixUrl(d.cover_url),
        }))
        const total = res.total || list.length
        this.setData({
          list: this.data.page === 1 ? list : this.data.list.concat(list),
          hasMore: this.data.page * 20 < total,
          page: this.data.page + 1,
          loading: false,
          refreshing: false,
        })
      })
      .catch((err) => {
        console.error('loadDramas error:', err)
        this.setData({ loading: false, refreshing: false })
      })
  },

  onRefresh() {
    this.setData({
      refreshing: true,
      page: 1,
      hasMore: true,
    })
    this.loadDramas()
  },

  onScrollToLower() {
    this.loadDramas()
  },

  onDramaTap(e) {
    const drama = e.detail.drama
    wx.navigateTo({ url: `/pages/player/player?id=${drama.id}` })
  },

  onShareAppMessage() {
    return { title: '短剧分类', path: '/pages/category/category' }
  },
})
