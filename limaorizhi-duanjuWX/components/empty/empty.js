// components/empty/empty.js
const icons = require('../../utils/icons')

Component({
  properties: {
    text: {
      type: String,
      value: '暂无数据',
    },
    icon: {
      type: String,
      value: '',
    },
    show: {
      type: Boolean,
      value: true,
    },
  },
})
