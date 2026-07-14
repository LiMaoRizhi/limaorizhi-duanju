// utils/auth.js — token 与用户存储管理

const TOKEN_KEY = 'token'
const USER_KEY = 'user'

/**
 * 获取 token
 * @returns {string}
 */
function getToken() {
  return wx.getStorageSync(TOKEN_KEY) || ''
}

/**
 * 保存 token
 * @param {string} token
 */
function setToken(token) {
  wx.setStorageSync(TOKEN_KEY, token)
}

/**
 * 获取用户信息
 * @returns {object|null}
 */
function getUser() {
  const user = wx.getStorageSync(USER_KEY)
  return user || null
}

/**
 * 保存用户信息
 * @param {object} user
 */
function setUser(user) {
  wx.setStorageSync(USER_KEY, user)
}

/**
 * 更新用户信息（合并已有字段）
 * @param {object} updates
 * @returns {object|null} 更新后的用户
 */
function updateUser(updates) {
  const user = getUser()
  if (user) {
    const newUser = Object.assign({}, user, updates)
    setUser(newUser)
    // 同步更新 globalData
    const app = getApp()
    if (app) {
      app.globalData.user = newUser
    }
    return newUser
  }
  return null
}

/**
 * 是否已登录
 * @returns {boolean}
 */
function isLoggedIn() {
  return !!getToken()
}

/**
 * 清除登录状态
 */
function clearAuth() {
  wx.removeStorageSync(TOKEN_KEY)
  wx.removeStorageSync(USER_KEY)
}

module.exports = {
  getToken,
  setToken,
  getUser,
  setUser,
  updateUser,
  isLoggedIn,
  clearAuth,
}
