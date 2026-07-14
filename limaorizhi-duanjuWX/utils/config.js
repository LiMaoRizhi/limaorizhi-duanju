// utils/config.js — 全局配置与 API 路径映射

// 开发/生产环境切换
const BASE_URL = 'http://localhost:8080'

/**
 * 修复相对路径 URL：后端返回的 /static/covers/xxx.jpg 等相对路径
 * 需要拼接 BASE_URL 才能在小程序中加载
 * @param {string} url - 原始 URL
 * @returns {string} 完整 URL
 */
function fixUrl(url) {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:')) return url
  if (url.startsWith('//')) return 'https:' + url
  return BASE_URL + (url.startsWith('/') ? url : '/' + url)
}

// API 路径映射表（与 Android ApiService.kt 完全对齐）
const API = {
  // ========== 用户认证 ==========
  wxLogin: '/api/auth/wx-login',
  emailLogin: '/api/auth/login',
  register: '/api/auth/register',
  sendCode: '/api/auth/send-code',
  resetPassword: '/api/auth/reset-password',
  userLogin: '/api/user/login',

  // ========== 用户信息 ==========
  userInfo: '/api/user/info',
  updateProfile: '/api/user/profile',
  uploadAvatar: '/api/user/avatar',

  // ========== 短剧 ==========
  dramas: '/api/dramas',
  dramaRecommend: '/api/dramas/recommend',
  dramaFollowing: '/api/dramas/following',
  dramaDetail: '/api/dramas',          // /api/dramas/:id
  dramaEpisodes: '/api/dramas',       // /api/dramas/:id/episodes
  recordPlay: '/api/dramas',          // /api/dramas/:id/play
  paidDramas: '/api/dramas/paid',

  // ========== 分类 ==========
  categories: '/api/categories',

  // ========== 用户互动 ==========
  toggleLike: '/api/user/like',
  toggleCollect: '/api/user/collect',
  collects: '/api/user/collects',
  likes: '/api/user/likes',
  saveHistory: '/api/user/history',
  history: '/api/user/history',
  historyByDrama: '/api/user/history', // /api/user/history/:dramaId
  followUser: '/api/user/follow',

  // ========== 申诉 ==========
  submitAppeal: '/api/user/appeal',

  // ========== 支付 ==========
  vipPlans: '/api/vip/plans',
  createOrder: '/api/payment/order',
  orderStatus: '/api/payment/order',  // /api/payment/order/:order_no
  checkUnlock: '/api/user/unlock',

  // ========== 签到 ==========
  checkInStatus: '/api/user/check-in/status',
  checkIn: '/api/user/check-in',

  // ========== 钻石 ==========
  diamondBalance: '/api/user/diamond/balance',
  diamondHistory: '/api/user/diamond/history',
  exchangeVip: '/api/diamond/exchange-vip',
  exchangeDrama: '/api/diamond/exchange-drama',
}

module.exports = {
  BASE_URL,
  API,
  fixUrl,
}
