// utils/format.js — 格式化工具

/**
 * 格式化数量（万/亿换算）
 * @param {number} count
 * @returns {string}
 */
function formatCount(count) {
  if (!count || count < 0) return '0'
  if (count >= 100000000) {
    return (count / 100000000).toFixed(1).replace(/\.0$/, '') + '亿'
  }
  if (count >= 10000) {
    return (count / 10000).toFixed(1).replace(/\.0$/, '') + '万'
  }
  return String(count)
}

/**
 * 格式化相对时间
 * @param {number|string|Date} timestamp
 * @returns {string}
 */
function formatTime(timestamp) {
  if (!timestamp) return ''
  const date = new Date(timestamp)
  const now = new Date()
  const diff = Math.floor((now - date) / 1000) // 秒

  if (diff < 60) return '刚刚'
  if (diff < 3600) return Math.floor(diff / 60) + '分钟前'
  if (diff < 86400) return Math.floor(diff / 3600) + '小时前'
  if (diff < 2592000) return Math.floor(diff / 86400) + '天前'

  const month = date.getMonth() + 1
  const day = date.getDate()

  // 同年只显示月日
  if (date.getFullYear() === now.getFullYear()) {
    return `${month}月${day}日`
  }
  return `${date.getFullYear()}年${month}月${day}日`
}

/**
 * 格式化时长（秒转 mm:ss 或 h:mm:ss）
 * @param {number} seconds
 * @returns {string}
 */
function formatDuration(seconds) {
  if (!seconds || seconds < 0) return '00:00'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  const pad = (n) => String(n).padStart(2, '0')

  if (h > 0) {
    return `${pad(h)}:${pad(m)}:${pad(s)}`
  }
  return `${pad(m)}:${pad(s)}`
}

/**
 * 格式化播放位置（毫秒转 mm:ss）
 * @param {number} ms
 * @returns {string}
 */
function formatPlayPosition(ms) {
  return formatDuration(Math.floor((ms || 0) / 1000))
}

/**
 * 格式化日期 YYYY-MM-DD
 * @param {number|string|Date} timestamp
 * @returns {string}
 */
function formatDate(timestamp) {
  if (!timestamp) return ''
  const date = new Date(timestamp)
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/**
 * 格式化日期时间 YYYY-MM-DD HH:mm
 * @param {number|string|Date} timestamp
 * @returns {string}
 */
function formatDateTime(timestamp) {
  if (!timestamp) return ''
  const date = new Date(timestamp)
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  const h = String(date.getHours()).padStart(2, '0')
  const min = String(date.getMinutes()).padStart(2, '0')
  return `${y}-${m}-${d} ${h}:${min}`
}

module.exports = {
  formatCount,
  formatTime,
  formatDuration,
  formatPlayPosition,
  formatDate,
  formatDateTime,
}
