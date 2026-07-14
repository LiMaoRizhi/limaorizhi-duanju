// components/skeleton/skeleton.js
Component({
  properties: {
    visible: {
      type: Boolean,
      value: true,
    },
    count: {
      type: Number,
      value: 3,
    },
    type: {
      type: String,
      value: 'card', // card / grid / list
    },
  },

  data: {
    items: [],
  },

  lifetimes: {
    attached() {
      this.genItems()
    },
  },

  observers: {
    'count': function () {
      this.genItems()
    },
  },

  methods: {
    genItems() {
      const items = []
      for (let i = 0; i < this.data.count; i++) {
        items.push(i)
      }
      this.setData({ items })
    },
  },
})
