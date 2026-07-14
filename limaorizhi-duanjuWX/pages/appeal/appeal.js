// pages/appeal/appeal.js — 申诉页
const { post } = require('../../utils/request')
const { API } = require('../../utils/config')
const icons = require('../../utils/icons')
const app = getApp()

Page({
  data: {
    statusBarHeight: 20,
    types: [
      { value: 'account_ban', label: '账号封禁' },
      { value: 'account_issue', label: '账号异常' },
      { value: 'other', label: '其他问题' },
    ],
    selectedType: 'account_ban',
    content: '',
    contact: '',
    submitting: false,
    // Android 图标
    icons: {
      arrowBack: icons.iconArrowBack,
      chevronRight: icons.iconChevronRight,
    },
  },

  onLoad() {
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
    })
  },

  onTypeChange(e) {
    this.setData({ selectedType: this.data.types[e.detail.value].value })
  },

  onContentInput(e) {
    this.setData({ content: e.detail.value })
  },

  onContactInput(e) {
    this.setData({ contact: e.detail.value })
  },

  onSubmit() {
    const { content, contact, selectedType } = this.data
    if (!content.trim()) {
      wx.showToast({ title: '请填写申诉内容', icon: 'none' })
      return
    }
    if (!contact.trim()) {
      wx.showToast({ title: '请填写联系方式', icon: 'none' })
      return
    }

    this.setData({ submitting: true })
    post(API.submitAppeal, {
      type: selectedType,
      content: content.trim(),
      contact: contact.trim(),
    })
      .then(() => {
        this.setData({ submitting: false })
        wx.showToast({ title: '提交成功', icon: 'success' })
        setTimeout(() => wx.navigateBack(), 1000)
      })
      .catch((err) => {
        this.setData({ submitting: false })
        wx.showToast({ title: err.message || '提交失败', icon: 'none' })
      })
  },

  onBack() {
    wx.navigateBack()
  },
})
