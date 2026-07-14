// pages/edit-profile/edit-profile.js — 编辑资料
const { get, put } = require('../../utils/request')
const { API, BASE_URL, fixUrl } = require('../../utils/config')
const { getUser } = require('../../utils/auth')
const icons = require('../../utils/icons')
const app = getApp()

Page({
  data: {
    username: '',
    avatar: '',
    statusBarHeight: 20,
    saving: false,
    // Android 图标
    icons: {
      arrowBack: icons.iconArrowBack,
      profile: icons.iconProfile,
      chevronRight: icons.iconChevronRight,
    },
  },

  onLoad() {
    this.setData({
      statusBarHeight: app.globalData.statusBarHeight,
    })
    this.loadUserInfo()
  },

  loadUserInfo() {
    get(API.userInfo)
      .then((user) => {
        this.setData({
          username: user.nickname || user.email || '',
          avatar: fixUrl(user.avatar_url),
        })
      })
      .catch(console.error)
  },

  // 昵称输入
  onUsernameInput(e) {
    this.setData({ username: e.detail.value })
  },

  // 选择头像
  onChooseAvatar() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      success: (res) => {
        const tempFilePath = res.tempFiles[0].tempFilePath
        this.uploadAvatar(tempFilePath)
      },
    })
  },

  // 上传头像
  uploadAvatar(filePath) {
    wx.showLoading({ title: '上传中...' })
    const token = app.globalData.token
    wx.uploadFile({
      url: BASE_URL + API.uploadAvatar,
      filePath: filePath,
      name: 'file',
      header: {
        Authorization: token ? `Bearer ${token}` : '',
      },
      success: (res) => {
        wx.hideLoading()
        try {
          const data = JSON.parse(res.data)
          if (data.code === 200 && data.data && data.data.avatar_url) {
            this.setData({ avatar: fixUrl(data.data.avatar_url) })
            wx.showToast({ title: '头像更新成功', icon: 'success' })
          } else {
            wx.showToast({ title: data.message || '上传失败', icon: 'none' })
          }
        } catch (e) {
          wx.showToast({ title: '上传失败', icon: 'none' })
        }
      },
      fail: () => {
        wx.hideLoading()
        wx.showToast({ title: '上传失败', icon: 'none' })
      },
    })
  },

  // 保存
  onSave() {
    const username = this.data.username.trim()
    if (!username) {
      wx.showToast({ title: '请输入昵称', icon: 'none' })
      return
    }
    this.setData({ saving: true })
    put(API.updateProfile, { nickname: username })
      .then((user) => {
        this.setData({ saving: false })
        // 更新本地用户信息
        const localUser = getUser() || {}
        localUser.username = username
        if (this.data.avatar) localUser.avatar_url = this.data.avatar
        app.globalData.user = localUser
        wx.showToast({ title: '保存成功', icon: 'success' })
        setTimeout(() => wx.navigateBack(), 500)
      })
      .catch((err) => {
        this.setData({ saving: false })
        wx.showToast({ title: err.message || '保存失败', icon: 'none' })
      })
  },

  onBack() {
    wx.navigateBack()
  },
})
