<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Film, WarningFilled, User, GoldMedal, Money } from '@element-plus/icons-vue'
import StatCard from '@/components/StatCard.vue'
import StatusTag from '@/components/StatusTag.vue'
import { getStats } from '@/api/stats'
import { listDramas } from '@/api/drama'
import { listAppeals } from '@/api/appeal'
import { dramaStatusDict, appealStatusDict, appealTypeLabel } from '@/utils/dict'
import { formatNumber, formatTime } from '@/utils/format'
import type { Stats, Drama, Appeal } from '@/types'

const router = useRouter()

const loading = ref(false)
const stats = ref<Stats | null>(null)
const recentDramas = ref<Drama[]>([])
const recentAppeals = ref<Appeal[]>([])

async function loadDashboard() {
  loading.value = true
  try {
    const [s, dramas, appeals] = await Promise.all([
      getStats(),
      listDramas({ page: 1, size: 5 }),
      listAppeals({ page: 1, size: 5 }),
    ])
    stats.value = s
    recentDramas.value = dramas.list
    recentAppeals.value = appeals.list
  } catch {
    // 已拦截器提示
  } finally {
    loading.value = false
  }
}

function goDramas() {
  router.push('/dramas')
}

function goAppeals() {
  router.push('/appeals')
}

function goUsers() {
  router.push('/users')
}

function goVipPlans() {
  router.push('/vip-plans')
}

function goOrders() {
  router.push('/orders')
}

onMounted(loadDashboard)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>仪表盘</h2>
      <p>核心运营数据一览</p>
    </div>

    <!-- 主统计卡片 -->
    <div class="stat-grid">
      <StatCard title="用户总数" :value="formatNumber(stats?.user_count || 0)" />
      <StatCard title="短剧总数" :value="formatNumber(stats?.drama_count || 0)" />
      <StatCard title="分类总数" :value="formatNumber(stats?.category_count || 0)" />
      <StatCard title="集数总数" :value="formatNumber(stats?.episode_count || 0)" />
    </div>

    <!-- 互动数据 -->
    <div class="stat-grid">
      <StatCard title="播放总量" :value="formatNumber(stats?.total_play_count || 0)" />
      <StatCard title="点赞总数" :value="formatNumber(stats?.total_like_count || 0)" />
      <StatCard title="收藏总数" :value="formatNumber(stats?.total_collect_count || 0)" />
      <StatCard title="媒体文件" :value="formatNumber(stats?.media_count || 0)" />
    </div>

    <!-- 支付营收数据 -->
    <div class="stat-grid">
      <StatCard title="VIP 用户数" :value="formatNumber(stats?.vip_user_count || 0)" />
      <StatCard title="订单总数" :value="formatNumber(stats?.order_count || 0)" />
      <StatCard title="已支付订单" :value="formatNumber(stats?.paid_order_count || 0)" />
      <StatCard title="总收入" :value="'¥' + (stats?.total_revenue || '0')" />
    </div>

    <!-- 快捷统计条 -->
    <div class="quick-bar">
      <div class="quick-item" @click="goUsers">
        <div class="qi-icon"><ElIcon><User /></ElIcon></div>
        <div class="qi-info">
          <div class="qi-label">今日新增用户</div>
          <div class="qi-value num">{{ stats?.new_user_today ?? 0 }}</div>
        </div>
      </div>
      <div class="quick-item" @click="goDramas">
        <div class="qi-icon"><ElIcon><Film /></ElIcon></div>
        <div class="qi-info">
          <div class="qi-label">已发布短剧</div>
          <div class="qi-value num">{{ stats?.published_drama ?? 0 }}</div>
        </div>
      </div>
      <div class="quick-item" @click="goVipPlans">
        <div class="qi-icon gold"><ElIcon><GoldMedal /></ElIcon></div>
        <div class="qi-info">
          <div class="qi-label">VIP 用户数</div>
          <div class="qi-value num">{{ stats?.vip_user_count ?? 0 }}</div>
        </div>
      </div>
      <div class="quick-item" @click="goOrders">
        <div class="qi-icon gold"><ElIcon><Money /></ElIcon></div>
        <div class="qi-info">
          <div class="qi-label">总收入(¥)</div>
          <div class="qi-value num">{{ stats?.total_revenue || '0' }}</div>
        </div>
      </div>
      <div class="quick-item" @click="goAppeals">
        <div class="qi-icon warn">
          <ElIcon><WarningFilled /></ElIcon>
        </div>
        <div class="qi-info">
          <div class="qi-label">待处理申诉</div>
          <div class="qi-value num" :class="{ 'text-warn': (stats?.pending_appeal ?? 0) > 0 }">
            {{ stats?.pending_appeal ?? 0 }}
          </div>
        </div>
      </div>
    </div>

    <!-- 最近短剧 + 最近申诉 -->
    <div class="dual-col">
      <!-- 最近短剧 -->
      <div class="page-card">
        <div class="card-header">
          <div class="card-title">
            <ElIcon><Film /></ElIcon>
            <span>最近添加的短剧</span>
          </div>
          <ElButton text type="primary" @click="goDramas">查看全部 →</ElButton>
        </div>
        <ElTable :data="recentDramas" stripe style="width: 100%">
          <ElTableColumn label="封面" width="80">
            <template #default="{ row }">
              <img
                v-if="row.cover_url"
                :src="row.cover_url"
                class="table-cover"
                style="width: 50px; height: 65px"
              />
              <div v-else class="cover-placeholder">无</div>
            </template>
          </ElTableColumn>
          <ElTableColumn prop="title" label="标题" min-width="160" show-overflow-tooltip />
          <ElTableColumn label="分类" width="100">
            <template #default="{ row }">
              {{ row.category?.name || '-' }}
            </template>
          </ElTableColumn>
          <ElTableColumn label="播放量" width="110">
            <template #default="{ row }">
              <span class="num">{{ formatNumber(row.play_count) }}</span>
            </template>
          </ElTableColumn>
          <ElTableColumn label="状态" width="100">
            <template #default="{ row }">
              <StatusTag :dict="dramaStatusDict" :value="row.status" />
            </template>
          </ElTableColumn>
          <ElTableColumn label="创建时间" width="160">
            <template #default="{ row }">
              {{ formatTime(row.created_at) }}
            </template>
          </ElTableColumn>
        </ElTable>
      </div>

      <!-- 最近申诉 -->
      <div class="page-card">
        <div class="card-header">
          <div class="card-title">
            <ElIcon><WarningFilled /></ElIcon>
            <span>最近申诉</span>
          </div>
          <ElButton text type="primary" @click="goAppeals">查看全部 →</ElButton>
        </div>
        <ElTable :data="recentAppeals" stripe style="width: 100%">
          <ElTableColumn label="用户" width="120">
            <template #default="{ row }">
              {{ row.user?.nickname || row.user?.username || '#' + row.user_id }}
            </template>
          </ElTableColumn>
          <ElTableColumn label="类型" width="100">
            <template #default="{ row }">
              {{ appealTypeLabel(row.type) }}
            </template>
          </ElTableColumn>
          <ElTableColumn label="状态" width="100">
            <template #default="{ row }">
              <StatusTag :dict="appealStatusDict" :value="row.status" />
            </template>
          </ElTableColumn>
          <ElTableColumn label="提交时间" width="160">
            <template #default="{ row }">
              {{ formatTime(row.created_at) }}
            </template>
          </ElTableColumn>
        </ElTable>
        <div v-if="recentAppeals.length === 0" class="empty-tip">暂无申诉记录</div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.page-header {
  margin-bottom: 20px;
  h2 {
    margin: 0 0 4px 0;
    font-size: 20px;
    font-weight: 600;
    color: var(--text-primary);
  }
  p {
    margin: 0;
    font-size: 13px;
    color: var(--text-secondary);
  }
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}

.quick-bar {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}

.quick-item {
  background: rgba(59, 130, 246, 0.06);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border-radius: var(--radius-card);
  padding: 18px 20px;
  display: flex;
  align-items: center;
  gap: 14px;
  box-shadow: var(--shadow-sm);
  border: 1px solid rgba(59, 130, 246, 0.12);
  cursor: pointer;
  transition: all 0.25s ease;
  &:hover {
    transform: translateY(-2px);
    box-shadow: var(--shadow-md);
    border-color: rgba(59, 130, 246, 0.2);
    background: rgba(59, 130, 246, 0.09);
  }

  .qi-icon {
    width: 40px;
    height: 40px;
    border-radius: 10px;
    background: rgba(59, 130, 246, 0.15);
    display: flex;
    align-items: center;
    justify-content: center;
    color: #2563eb;
    font-size: 20px;
    flex-shrink: 0;
    &.warn {
      background: rgba(245, 158, 11, 0.15);
      color: #f59e0b;
    }
    &.gold {
      background: rgba(234, 179, 8, 0.15);
      color: #ca8a04;
    }
  }
  .qi-label {
    font-size: 12px;
    color: var(--text-secondary);
    margin-bottom: 4px;
  }
  .qi-value {
    font-size: 24px;
    font-weight: 700;
    color: var(--text-primary);
    line-height: 1.1;
    &.text-warn {
      color: #f59e0b;
    }
  }
}

.dual-col {
  display: grid;
  grid-template-columns: 1.5fr 1fr;
  gap: 16px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;

  .card-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
  }
}

.cover-placeholder {
  width: 50px;
  height: 65px;
  background: #f0f2f5;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #cbd5e1;
  font-size: 12px;
}

.empty-tip {
  text-align: center;
  padding: 24px 0;
  color: var(--text-secondary);
  font-size: 13px;
}

@media (max-width: 1024px) {
  .stat-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .quick-bar {
    grid-template-columns: repeat(3, 1fr);
  }
  .dual-col {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .stat-grid {
    grid-template-columns: 1fr;
  }
  .quick-bar {
    grid-template-columns: 1fr;
  }
}
</style>
