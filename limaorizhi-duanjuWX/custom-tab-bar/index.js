// custom-tab-bar/index.js — 自定义底部导航栏
const icons = require('../utils/icons')

Component({
  data: {
    selected: 0,
    color: '#536471',
    selectedColor: '#1d9bf0',
    list: [
      {
        pagePath: '/pages/home/home',
        text: '首页',
        iconPath: icons.tabHomeInactive,
        selectedIconPath: icons.tabHomeActive,
      },
      {
        pagePath: '/pages/category/category',
        text: '分类',
        iconPath: icons.tabCategoryInactive,
        selectedIconPath: icons.tabCategoryActive,
      },
      {
        pagePath: '/pages/more/more',
        text: '更多',
        iconPath: icons.tabMoreInactive,
        selectedIconPath: icons.tabMoreActive,
      },
    ],
  },

  methods: {
    onTap(e) {
      const index = e.currentTarget.dataset.index
      const path = e.currentTarget.dataset.path
      this.setData({ selected: index })
      wx.switchTab({ url: path })
    },
  },
})
