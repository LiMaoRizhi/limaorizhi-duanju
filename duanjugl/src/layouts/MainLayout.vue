<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import {
  Odometer,
  User,
  Collection,
  Film,
  Picture,
  Fold,
  Expand,
  ArrowDown,
  SwitchButton,
  HomeFilled,
  Warning,
  GoldMedal,
  Money,
  Coin,
  Setting,
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const appStore = useAppStore()

interface MenuItem {
  index: string
  title: string
  icon: Component
  route: string
}

const menus: MenuItem[] = [
  { index: 'dashboard', title: '仪表盘', icon: Odometer, route: '/dashboard' },
  { index: 'users', title: '用户管理', icon: User, route: '/users' },
  { index: 'categories', title: '分类管理', icon: Collection, route: '/categories' },
  { index: 'dramas', title: '短剧管理', icon: Film, route: '/dramas' },
  { index: 'media', title: '媒体库', icon: Picture, route: '/media' },
  { index: 'vip-plans', title: '套餐管理', icon: GoldMedal, route: '/vip-plans' },
  { index: 'orders', title: '订单管理', icon: Money, route: '/orders' },
  { index: 'diamonds', title: '钻石流水', icon: Coin, route: '/diamonds' },
  { index: 'appeals', title: '申诉管理', icon: Warning, route: '/appeals' },
  { index: 'config', title: '系统配置', icon: Setting, route: '/config' },
]

const activeMenu = computed(() => {
  if (route.path.startsWith('/users')) return 'users'
  if (route.path.startsWith('/categories')) return 'categories'
  if (route.path.startsWith('/dramas')) return 'dramas'
  if (route.path.startsWith('/media')) return 'media'
  if (route.path.startsWith('/vip-plans')) return 'vip-plans'
  if (route.path.startsWith('/orders')) return 'orders'
  if (route.path.startsWith('/diamonds')) return 'diamonds'
  if (route.path.startsWith('/appeals')) return 'appeals'
  if (route.path.startsWith('/config')) return 'config'
  return 'dashboard'
})

const breadcrumb = computed(() => {
  const items: { title: string; route?: string }[] = [{ title: '首页', route: '/dashboard' }]
  const title = route.meta.title as string | undefined
  if (title && route.name !== 'Dashboard') {
    const parent = route.meta.parent as string | undefined
    if (parent === 'Dramas') {
      items.push({ title: '短剧管理', route: '/dramas' })
    }
    items.push({ title })
  }
  return items
})

function handleMenuSelect(index: string) {
  const item = menus.find((m) => m.index === index)
  if (item) router.push(item.route)
}

async function handleLogout() {
  try {
    await ElMessageBox.confirm('确定退出登录吗?', '提示', {
      type: 'warning',
      confirmButtonText: '退出',
      cancelButtonText: '取消',
    })
    await authStore.logout()
    router.replace('/login')
  } catch {
    // 用户取消
  }
}

function goHome() {
  router.push('/dashboard')
}
</script>

<template>
  <div class="layout" :class="{ collapsed: appStore.sidebarCollapsed }">
    <!-- 侧栏 - 白色磨砂毛玻璃 + 液态光斑 -->
    <aside class="sidebar">
      <!-- 液态渐变光斑背景 -->
      <div class="liquid-bg">
        <div class="blob blob-1"></div>
        <div class="blob blob-2"></div>
        <div class="blob blob-3"></div>
      </div>
      <!-- 噪点纹理 -->
      <div class="noise-layer"></div>

      <div class="sidebar-inner">
        <div class="sidebar-logo" @click="goHome">
            <div class="logo-mark"><img src="/logo.png" alt="Brisk TV" /></div>
            <transition name="fade">
              <div v-show="!appStore.sidebarCollapsed" class="logo-text">
                <div class="logo-title">Brisk TV</div>
                <div class="logo-subtitle">Admin Console</div>
              </div>
            </transition>
          </div>

        <ElMenu
          :default-active="activeMenu"
          :key="activeMenu"
          :collapse="appStore.sidebarCollapsed"
          :collapse-transition="false"
          active-text-color="#2563eb"
          class="sidebar-menu"
          @select="handleMenuSelect"
        >
          <ElMenuItem v-for="m in menus" :key="m.index" :index="m.index">
            <ElIcon><component :is="m.icon" /></ElIcon>
            <template #title>{{ m.title }}</template>
          </ElMenuItem>
        </ElMenu>

        <div class="sidebar-footer">
          <div class="version">v1.0.0</div>
        </div>
      </div>
    </aside>

    <!-- 主区 -->
    <div class="main">
      <!-- 顶部栏 - 毛玻璃 -->
      <header class="header">
        <div class="header-left">
          <button class="collapse-btn" @click="appStore.toggleSidebar">
            <ElIcon :size="18">
              <Fold v-if="!appStore.sidebarCollapsed" />
              <Expand v-else />
            </ElIcon>
          </button>
          <ElBreadcrumb separator="/" class="breadcrumb">
            <ElBreadcrumbItem
              v-for="(item, idx) in breadcrumb"
              :key="idx"
              :to="item.route ? { path: item.route } : undefined"
            >
              {{ item.title }}
            </ElBreadcrumbItem>
          </ElBreadcrumb>
        </div>
        <div class="header-right">
          <ElDropdown trigger="click" @command="(cmd) => cmd === 'logout' && handleLogout()">
            <div class="user-info">
              <div class="avatar">{{ authStore.username.charAt(0).toUpperCase() }}</div>
              <span class="username">{{ authStore.username }}</span>
              <ElIcon class="arrow"><ArrowDown /></ElIcon>
            </div>
            <template #dropdown>
              <ElDropdownMenu>
                <ElDropdownItem disabled>
                  <ElIcon><HomeFilled /></ElIcon>
                  {{ authStore.role }}
                </ElDropdownItem>
                <ElDropdownItem divided command="logout">
                  <ElIcon><SwitchButton /></ElIcon>
                  退出登录
                </ElDropdownItem>
              </ElDropdownMenu>
            </template>
          </ElDropdown>
        </div>
      </header>

      <!-- 内容区 -->
      <main class="content">
        <RouterView v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </RouterView>
      </main>
    </div>
  </div>
</template>

<style scoped lang="scss">
@use '../styles/liquid.scss' as *;

.layout {
  display: flex;
  height: 100vh;
  --sb-width: var(--sidebar-width);
  &.collapsed {
    --sb-width: var(--sidebar-collapsed-width);
  }
}

/* === 侧栏 - 白色磨砂毛玻璃 + 液态光斑 === */
.sidebar {
  position: relative;
  width: var(--sb-width);
  background: var(--sidebar-bg);
  backdrop-filter: blur(40px) saturate(180%);
  -webkit-backdrop-filter: blur(40px) saturate(180%);
  border-right: 1px solid var(--sidebar-border);
  color: var(--sidebar-text);
  display: flex;
  flex-direction: column;
  transition: width 0.28s ease;
  overflow: hidden;
  flex-shrink: 0;
  box-shadow: 4px 0 24px rgba(0, 0, 0, 0.04);
}

/* 液态渐变光斑 - 黑白灰调 */
.liquid-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 0;
}

.blob {
  @include liquid-blob-base;
  opacity: 0.35;
}

.blob-1 {
  width: 320px;
  height: 320px;
  background: radial-gradient(circle at 30% 30%, #ffffff, #d4d4d4);
  top: -80px;
  left: -60px;
  animation: liquidMorph1 18s ease-in-out infinite;
}

.blob-2 {
  width: 380px;
  height: 380px;
  background: radial-gradient(circle at 40% 40%, #e5e5e5, #a3a3a3);
  bottom: -120px;
  right: -100px;
  animation: liquidMorph2 22s ease-in-out infinite;
}

.blob-3 {
  width: 240px;
  height: 240px;
  background: radial-gradient(circle at 50% 50%, #f5f5f5, #737373);
  top: 45%;
  left: 40%;
  opacity: 0.25;
  animation: liquidMorph3 16s ease-in-out infinite;
}

/* 液态形变动画关键帧已抽到 global.scss，全局唯一避免覆盖冲突 */

/* 噪点纹理 */
.noise-layer {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0.02;
  background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 256 256' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='4' /%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)' /%3E%3C/svg%3E");
  z-index: 1;
}

.sidebar-inner {
  position: relative;
  z-index: 2;
  display: flex;
  flex-direction: column;
  height: 100%;
}

.sidebar-logo {
  height: var(--header-height);
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 20px;
  cursor: pointer;
  border-bottom: 1px solid var(--sidebar-border);

  .logo-mark {
    width: 32px;
    height: 32px;
    border-radius: 8px;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
  }
  .logo-title {
    font-size: 15px;
    font-weight: 700;
    color: var(--text-primary);
    white-space: nowrap;
    letter-spacing: -0.2px;
  }
  .logo-subtitle {
    font-size: 10px;
    color: var(--text-secondary);
    letter-spacing: 0.5px;
    margin-top: 1px;
  }
}

.sidebar-menu {
  flex: 1;
  border-right: none;
  background: transparent;
  padding: 12px 10px;
  overflow-y: auto;
  overflow-x: hidden;
  --el-menu-active-color: #2563eb;
  --el-menu-bg-color: transparent;
  --el-menu-hover-bg-color: transparent;

  :deep(.el-menu-item) {
    color: var(--sidebar-text);
    border-radius: 10px;
    margin-bottom: 4px;
    height: 44px;
    line-height: 44px;
    font-weight: 500;
    transition: all 0.2s ease;

    &:hover {
      background: var(--sidebar-hover);
      color: var(--text-primary);
    }
    &.is-active {
      background: rgba(59, 130, 246, 0.12) !important;
      backdrop-filter: blur(20px) saturate(180%);
      -webkit-backdrop-filter: blur(20px) saturate(180%);
      color: #2563eb !important;
      font-weight: 600;
    }
  }
}

.sidebar-footer {
  padding: 12px 20px;
  border-top: 1px solid var(--sidebar-border);
  .version {
    font-size: 11px;
    color: var(--text-secondary);
    text-align: center;
    letter-spacing: 0.5px;
  }
}

.main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-width: 0;
}

.header {
  height: var(--header-height);
  background: rgba(255, 255, 255, 0.7);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border-bottom: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  flex-shrink: 0;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.03);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.collapse-btn {
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  cursor: pointer;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
  transition: all 0.2s;
  &:hover {
    background: rgba(0, 0, 0, 0.05);
    color: var(--text-primary);
  }
}

.breadcrumb {
  font-size: 13px;
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: 10px;
  cursor: pointer;
  transition: background 0.2s;
  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }
  .avatar {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    background: linear-gradient(135deg, #0a0a0a 0%, #404040 100%);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 13px;
    font-weight: 600;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
  }
  .username {
    font-size: 13px;
    color: var(--text-primary);
    font-weight: 600;
  }
  .arrow {
    color: var(--text-secondary);
    font-size: 12px;
  }
}

.content {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  background: var(--content-bg);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
