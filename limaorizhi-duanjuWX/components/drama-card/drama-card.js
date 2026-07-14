// components/drama-card/drama-card.js
const { formatCount } = require('../../utils/format')
const icons = require('../../utils/icons')

Component({
  properties: {
    drama: {
      type: Object,
      value: null,
    },
    showActions: {
      type: Boolean,
      value: true,
    },
  },

  lifetimes: {
    attached() {
      this.updateDisplay()
    },
  },

  observers: {
    'drama': function () {
      this.updateDisplay()
    },
  },

  data: {
    statusText: '',
    statusClass: '',
    playCountText: '',
    episodesText: '',
    tagsText: '',
    // Android 图标
    iconLike: icons.iconLike,
    iconLikeActive: icons.iconLikeActive,
    iconCollect: icons.iconBookmark,
    iconCollectActive: icons.iconBookmarkActive,
    iconShare: icons.iconShare,
  },

  methods: {
    updateDisplay() {
      const d = this.data.drama
      if (!d) return

      // 发布状态徽章
      let statusText = '', statusClass = ''
      if (d.status === 1) {
        statusText = '连载中'
        statusClass = 'status-ongoing'
      } else if (d.status === 2) {
        statusText = '已下架'
        statusClass = 'status-offline'
      }

      // 播放量
      const playCountText = formatCount(d.play_count) + '播放'

      // 集数
      const episodesText = '共' + (d.total_episodes || 0) + '集'

      // 标签
      let tagsText = ''
      if (d.tags) {
        tagsText = d.tags.split(',').filter(t => t.trim()).map(t => '#' + t.trim()).join(' ')
      }

      this.setData({ statusText, statusClass, playCountText, episodesText, tagsText })
    },

    onTap() {
      this.triggerEvent('tap', { drama: this.data.drama })
    },

    onLike(e) {
      e.stopPropagation()
      this.triggerEvent('like', { drama: this.data.drama })
    },

    onCollect(e) {
      e.stopPropagation()
      this.triggerEvent('collect', { drama: this.data.drama })
    },

    onShare(e) {
      e.stopPropagation()
      this.triggerEvent('share', { drama: this.data.drama })
    },

    onCoverError(e) {
      // 封面加载失败，设置默认背景
    },
  },
})
