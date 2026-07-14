<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Refresh, Search } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import { listOrders } from '@/api/order'
import { orderStatusDict, orderSubjectTypeLabel } from '@/utils/dict'
import { formatTime } from '@/utils/format'
import type { Order } from '@/types'

const loading = ref(false)
const list = ref<Order[]>([])
const total = ref(0)
const query = reactive({
  page: 1,
  size: 20,
  status: undefined as number | undefined,
  subject_type: undefined as string | undefined,
  order_no: '',
})

async function load() {
  loading.value = true
  try {
    const data = await listOrders({
      page: query.page,
      size: query.size,
      status: query.status,
      subject_type: query.subject_type,
      order_no: query.order_no || undefined,
    })
    list.value = data.list || []
    total.value = data.total
  } catch {
    // 已拦截器提示
  } finally {
    loading.value = false
  }
}

function onSearch() {
  query.page = 1
  load()
}

function onReset() {
  query.status = undefined
  query.subject_type = undefined
  query.order_no = ''
  query.page = 1
  load()
}

function onPageChange(page: number) {
  query.page = page
  load()
}

function onSizeChange(size: number) {
  query.size = size
  query.page = 1
  load()
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>订单管理</h2>
      <p>查看所有支付订单记录</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElInput
          v-model="query.order_no"
          placeholder="搜索订单号"
          clearable
          :prefix-icon="Search"
          style="width: 220px"
          @keyup.enter="onSearch"
          @clear="onSearch"
        />
        <ElSelect
          v-model="query.status"
          placeholder="全部状态"
          clearable
          style="width: 130px"
          @change="onSearch"
        >
          <ElOption
            v-for="item in orderStatusDict"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
        <ElSelect
          v-model="query.subject_type"
          placeholder="全部类型"
          clearable
          style="width: 130px"
          @change="onSearch"
        >
          <ElOption label="VIP会员" value="vip" />
          <ElOption label="短剧解锁" value="drama" />
        </ElSelect>
        <ElButton :icon="Search" type="primary" @click="onSearch">搜索</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="order_no" label="订单号" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="num" style="font-size: 12px">{{ row.order_no }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="用户" min-width="120">
          <template #default="{ row }">
            {{ row.user?.nickname || row.user?.username || '#' + row.user_id }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="商品类型" width="110">
          <template #default="{ row }">
            {{ orderSubjectTypeLabel(row.subject_type) }}
          </template>
        </ElTableColumn>
        <ElTableColumn prop="subject_name" label="商品名称" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">
            <span style="font-weight: 500">{{ row.subject_name }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="金额" width="100">
          <template #default="{ row }">
            <span class="num" style="font-weight: 600; color: #e6532c">¥{{ row.amount }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="支付方式" width="100">
          <template #default="{ row }">
            <span v-if="row.pay_method === 'alipay'" style="font-size: 13px">支付宝</span>
            <span v-else style="color: var(--text-secondary)">{{ row.pay_method || '-' }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="100">
          <template #default="{ row }">
            <StatusTag :dict="orderStatusDict" :value="row.status" />
          </template>
        </ElTableColumn>
        <ElTableColumn prop="alipay_trade_no" label="支付宝交易号" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.alipay_trade_no" class="num" style="font-size: 12px; color: var(--text-secondary)">
              {{ row.alipay_trade_no }}
            </span>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="支付时间" width="160">
          <template #default="{ row }">
            <span v-if="row.paid_at">{{ formatTime(row.paid_at) }}</span>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" width="160">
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
          @current-change="onPageChange"
          @size-change="onSizeChange"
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
.toolbar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  align-items: center;
}
.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
