// utils/request.js — Promise 封装 wx.request
const { BASE_URL } = require('./config')
const { getToken, clearAuth } = require('./auth')

/**
 * 通用请求方法
 * @param {string} method - GET / POST / PUT / DELETE
 * @param {string} path - API 路径
 * @param {object} options - { data, params, header }
 * @returns {Promise<object>} 响应数据 data 字段
 */
function request(method, path, options = {}) {
  return new Promise((resolve, reject) => {
    // 构建 URL（拼接 query params）
    let url = BASE_URL + path
    if (options.params) {
      const qs = Object.keys(options.params)
        .filter(k => options.params[k] !== undefined && options.params[k] !== null)
        .map(k => `${encodeURIComponent(k)}=${encodeURIComponent(options.params[k])}`)
        .join('&')
      if (qs) url += '?' + qs
    }

    // 构建 header
    const header = Object.assign({ 'Content-Type': 'application/json' }, options.header || {})
    const token = getToken()
    if (token) {
      header['Authorization'] = 'Bearer ' + token
    }

    wx.request({
      url,
      method,
      data: options.data,
      header,
      timeout: 15000,
      success: (res) => {
        // HTTP 状态码非 200
        if (res.statusCode < 200 || res.statusCode >= 300) {
          reject(new Error(`HTTP ${res.statusCode}`))
          return
        }

        const body = res.data
        // 后端统一响应格式: { code: 200, message: "...", data: ... }
        if (body && body.code === 200) {
          resolve(body.data)
        } else if (body && body.code === 401) {
          // 401: 未授权，清除登录状态并跳转登录页
          clearAuth()
          const app = getApp()
          if (app) {
            app.globalData.token = ''
            app.globalData.user = null
          }
          // 避免重复跳转
          const pages = getCurrentPages()
          const current = pages[pages.length - 1]
          if (current && current.route !== 'pages/login/login') {
            wx.navigateTo({ url: '/pages/login/login' })
          }
          reject(new Error(body.message || '登录已过期，请重新登录'))
        } else {
          reject(new Error((body && body.message) || '请求失败'))
        }
      },
      fail: (err) => {
        reject(new Error('网络错误，请检查网络连接'))
      },
    })
  })
}

// 快捷方法
function get(path, params, options = {}) {
  return request('GET', path, Object.assign({ params }, options))
}

function post(path, data, options = {}) {
  return request('POST', path, Object.assign({ data }, options))
}

function put(path, data, options = {}) {
  return request('PUT', path, Object.assign({ data }, options))
}

function del(path, params, options = {}) {
  return request('DELETE', path, Object.assign({ params }, options))
}

/**
 * 文件上传
 * @param {string} path - API 路径
 * @param {string} filePath - 本地文件路径
 * @param {string} name - 文件字段名，默认 'file'
 * @param {object} formData - 额外表单数据
 * @returns {Promise<object>}
 */
function upload(path, filePath, name = 'file', formData = {}) {
  return new Promise((resolve, reject) => {
    const token = getToken()
    const header = {}
    if (token) {
      header['Authorization'] = 'Bearer ' + token
    }

    wx.uploadFile({
      url: BASE_URL + path,
      filePath,
      name,
      formData,
      header,
      success: (res) => {
        if (res.statusCode < 200 || res.statusCode >= 300) {
          reject(new Error(`HTTP ${res.statusCode}`))
          return
        }
        try {
          const body = JSON.parse(res.data)
          if (body.code === 200) {
            resolve(body.data)
          } else if (body.code === 401) {
            clearAuth()
            reject(new Error(body.message || '登录已过期'))
          } else {
            reject(new Error(body.message || '上传失败'))
          }
        } catch (e) {
          reject(new Error('解析响应失败'))
        }
      },
      fail: (err) => {
        reject(new Error('网络错误，请检查网络连接'))
      },
    })
  })
}

module.exports = {
  request,
  get,
  post,
  put,
  del,
  upload,
}
