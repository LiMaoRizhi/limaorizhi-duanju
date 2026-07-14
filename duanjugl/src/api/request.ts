import axios, { type AxiosInstance, type AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import router from '@/router'

const USER_KEY = 'admin_user'

// 用户信息存储在 sessionStorage（仅 username/role，不含 token）
// token 由 httpOnly Cookie 管理，JS 无法读取，防 XSS 盗取
export function getUser<T = { username: string; role: string }>(): T | null {
  const raw = sessionStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw) as T
  } catch {
    return null
  }
}

export function setUser(user: { username: string; role: string }) {
  sessionStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function clearAuth() {
  sessionStorage.removeItem(USER_KEY)
}

const instance: AxiosInstance = axios.create({
  // 生产构建可通过 VITE_API_BASE 指定后端地址；默认走同源（由后端或反向代理托管）
  baseURL: import.meta.env.VITE_API_BASE || '/',
  timeout: 30000,
  // 携带 httpOnly Cookie（admin_token），后端自动读取
  withCredentials: true,
})

// 请求拦截器：无需手动注入 Authorization，Cookie 自动携带
instance.interceptors.request.use(
  (config) => config,
  (error) => Promise.reject(error),
)

// 响应拦截器:统一处理
instance.interceptors.response.use(
  (response: AxiosResponse) => {
    const res = response.data
    // 文件下载场景直接返回
    if (response.config.responseType === 'blob') {
      return response
    }
    if (res.code === 200) {
      return res.data
    }
    // 后端所有响应均返回 HTTP 200，认证失败写在 body 的 code 字段中
    // 需在此处拦截业务码 401，触发登出和重定向（HTTP 层的 401 走 error 分支处理）
    if (res.code === 401) {
      const wasLoggedIn = !!getUser()
      clearAuth()
      import('@/stores/auth').then(({ useAuthStore }) => useAuthStore().logout())
      if (wasLoggedIn) {
        // 已登录用户会话过期
        ElMessage.error('登录已过期,请重新登录')
      } else if (response.config.url?.includes('/admin/login')) {
        // 登录接口返回 401 = 用户名或密码错误，必须提示用户
        ElMessage.error(res.message || '用户名或密码错误')
      }
      // wasLoggedIn 为 false 且非登录接口（如 /admin/me 首次检查）时静默处理
      if (router.currentRoute.value.path !== '/login') {
        router.replace(`/login?redirect=${encodeURIComponent(router.currentRoute.value.fullPath)}`)
      }
      return Promise.reject(new Error(res.message || '登录已过期'))
    }
    // 业务错误
    ElMessage.error(res.message || '请求失败')
    return Promise.reject(new Error(res.message || '请求失败'))
  },
  (error) => {
    const status = error.response?.status
    const msg = error.response?.data?.message
    if (status === 401) {
      clearAuth()
      // 同步重置 Pinia store，避免 store 中残留过期 user 导致
      // Login.vue 误判已登录进而与路由守卫形成重定向死循环
      import('@/stores/auth').then(({ useAuthStore }) => useAuthStore().logout())
      ElMessage.error(msg || '登录已过期,请重新登录')
      if (router.currentRoute.value.path !== '/login') {
        router.replace(`/login?redirect=${encodeURIComponent(router.currentRoute.value.fullPath)}`)
      }
    } else if (status === 403) {
      ElMessage.error(msg || '无权限访问')
    } else if (status === 404) {
      ElMessage.error(msg || '资源不存在')
    } else if (status && status >= 500) {
      ElMessage.error(msg || '服务器异常,请稍后再试')
    } else if (error.code === 'ECONNABORTED') {
      ElMessage.error('请求超时,请检查网络')
    } else if (!error.response) {
      ElMessage.error('网络异常,请确认后端是否启动(端口 8080)')
    } else {
      ElMessage.error(msg || error.message || '请求失败')
    }
    return Promise.reject(error)
  },
)

export default instance
