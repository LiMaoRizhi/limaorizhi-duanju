<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search, Refresh } from '@element-plus/icons-vue'
import { listDiamondTransactions } from '@/api/diamond'
import { formatTime } from '@/utils/format'
import type { DiamondTransaction } from '@/types'

const loading = ref(false)
const list = ref<DiamondTransaction[]>([])
const total = ref(0)
const query = reactive({
  page: 1,
  size: 20,
  type: '',
  user_id: undefined as number | undefined,
})

const typeOptions = [
  { label: '全部', value: '' },
  { label: '签到获取', value: 'checkin' },
  { label: '兑换VIP', value: 'vip' },
  { label: '兑换短剧', value: 'drama' },
  { label: '管理员调整', value: 'admin' },
]

const typeTagType: Record<string, 'primary' | 'success' | 'warning' | 'danger' | 'info'> = {
  checkin: 'success',
  vip: 'warning',
  drama: 'primary',
  admin: 'danger',
}

const typeLabel: Record<string, string> = {
  checkin: '签到获取',
  vip: '兑换VIP',
  drama: '兑换短剧',
  admin: '管理员调整',
}

async function load() {
  loading.value = true
  try {
    const res = await listDiamondTransactions({
      page: query.page,
      size: query.size,
      type: query.type || undefined,
      user_id: query.user_id || undefined,
    })
    list.value = res.list || []
    total.value = res.total
  } catch {
    // ignore
  } finally {
    loading.value = false
  }
}

function onSearch() {
  query.page = 1
  load()
}

function onReset() {
  query.type = ''
  query.user_id = undefined
  query.page = 1
  load()
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>钻石流水</h2>
      <p>查看所有用户的钻石变动记录</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElSelect v-model="query.type" placeholder="变动类型" clearable style="width: 140px" @change="onSearch">
          <ElOption
            v-for="opt in typeOptions"
            :key="opt.value"
            :label="opt.label"
            :value="opt.value"
          />
        </ElSelect>
        <ElInput
          v-model.number="query.user_id"
          placeholder="用户ID"
          clearable
          style="width: 120px"
          @keyup.enter="onSearch"
          @clear="onSearch"
        />
        <ElButton :icon="Search" type="primary" @click="onSearch">搜索</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn label="用户" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.user">{{ row.user.nickname || row.user.username }}</span>
            <span v-else class="num">UID:{{ row.user_id }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="变动数量" width="120">
          <template #default="{ row }">
            <span :class="row.amount > 0 ? 'amount-plus' : 'amount-minus'">
              {{ row.amount > 0 ? '+' + row.amount : row.amount }}
            </span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="类型" width="120">
          <template #default="{ row }">
            <ElTag :type="typeTagType[row.type] || 'info'" size="small">
              {{ typeLabel[row.type] || row.type }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="remark" label="说明" min-width="200" show-overflow-tooltip />
        <ElTableColumn label="时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination">
        <ElPagination
          v-model:current-page="query.page"
          v-model:page-size="query.size"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @current-change="load"
          @size-change="load"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.page-header {
  margin-bottom: 20px;
}
.page-header h2 {
  margin: 0 0 4px 0;
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
}
.page-header p {
  margin: 0;
  font-size: 13px;
  color: var(--text-secondary);
}
.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
.amount-plus {
  color: #16a34a;
  font-weight: 700;
}
.amount-minus {
  color: #dc2626;
  font-weight: 700;
}
</style>
