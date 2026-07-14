import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as loginApi, getMe, logout as logoutApi } from '@/api/auth'
import { getUser, setUser, clearAuth } from '@/api/request'
import type { LoginResult } from '@/types'

interface StoredUser {
  username: string
  role: string
}

export const useAuthStore = defineStore('auth', () => {
  // 初始状态从 sessionStorage 恢复（刷新页面后会话保持）
  // token 不在前端存储，由 httpOnly Cookie 管理
  const user = ref<StoredUser | null>(getUser<StoredUser>())

  const isLoggedIn = computed(() => !!user.value)
  const username = computed(() => user.value?.username || '')
  const role = computed(() => user.value?.role || '')

  async function login(username: string, password: string): Promise<LoginResult> {
    const result = await loginApi({ username, password })
    // 后端通过 Set-Cookie 下发 httpOnly token，前端只需保存用户信息
    user.value = { username: result.username, role: result.role }
    setUser(user.value)
    return result
  }

  /** 调用 /admin/me 验证 Cookie 是否仍然有效，用于页面刷新后恢复会话 */
  async function fetchMe(): Promise<boolean> {
    try {
      const me = await getMe()
      user.value = { username: me.username, role: me.role }
      setUser(user.value)
      return true
    } catch {
      user.value = null
      clearAuth()
      return false
    }
  }

  async function logout() {
    user.value = null
    clearAuth()
    try {
      await logoutApi()
    } catch {
      // 忽略网络错误，本地状态已清除
    }
  }

  return { user, isLoggedIn, username, role, login, fetchMe, logout }
})
