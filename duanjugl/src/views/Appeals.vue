<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import { listAppeals, updateAppeal } from '@/api/appeal'
import { appealStatusDict, appealTypeLabel } from '@/utils/dict'
import { formatTime } from '@/utils/format'
import type { Appeal } from '@/types'

const loading = ref(false)
const list = ref<Appeal[]>([])
const total = ref(0)
const query = reactive({
  page: 1,
  size: 20,
  status: undefined as number | undefined,
})

// 处理弹窗
const dialogVisible = ref(false)
const dialogLoading = ref(false)
const currentAppeal = ref<Appeal | null>(null)
const reply = ref('')

async function load() {
  loading.value = true
  try {
    const data = await listAppeals({
      page: query.page,
      size: query.size,
      status: query.status,
    })
    list.value = data.list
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
  query.page = 1
  load()
}

function openDetail(row: Appeal) {
  currentAppeal.value = row
  reply.value = row.reply || ''
  dialogVisible.value = true
}

async function handleProcess(status: number) {
  if (!currentAppeal.value) return
  const action = status === 1 ? '通过' : '拒绝'
  try {
    await ElMessageBox.confirm(
      `确定${action}该申诉吗？${reply.value ? `\n回复：${reply.value}` : ''}`,
      '处理申诉',
      { type: 'warning', confirmButtonText: action, cancelButtonText: '取消' },
    )
    dialogLoading.value = true
    await updateAppeal(currentAppeal.value.id, { status, reply: reply.value })
    ElMessage.success(`已${action}`)
    dialogVisible.value = false
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // 已拦截器提示
    }
  } finally {
    dialogLoading.value = false
  }
}

function onPageChange(page: number) {
  query.page = page
  load()
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>申诉管理</h2>
      <p>查看和处理用户申诉</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElSelect
          v-model="query.status"
          placeholder="全部状态"
          clearable
          style="width: 140px"
          @change="onSearch"
        >
          <ElOption
            v-for="item in appealStatusDict"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn label="用户" min-width="120">
          <template #default="{ row }">
            {{ row.user?.nickname || row.user?.username || '#' + row.user_id }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="申诉类型" width="110">
          <template #default="{ row }">
            {{ appealTypeLabel(row.type) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="联系方式" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="num">{{ row.contact }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="申诉内容" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="content-preview">{{ row.content }}</span>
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
        <ElTableColumn label="操作" width="100" fixed="right">
          <template #default="scope">
            <ElButton text type="primary" size="small" @click="openDetail(scope.row as Appeal)">
              {{ scope.row.status === 0 ? '处理' : '查看' }}
            </ElButton>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination">
        <ElPagination
          v-model:current-page="query.page"
          :page-size="query.size"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="onPageChange"
        />
      </div>
    </div>

    <!-- 申诉详情弹窗 -->
    <ElDialog
      v-model="dialogVisible"
      title="申诉详情"
      width="600px"
      :close-on-click-modal="false"
    >
      <div v-if="currentAppeal" class="detail-content">
        <ElDescriptions :column="2" border>
          <ElDescriptionsItem label="ID">{{ currentAppeal.id }}</ElDescriptionsItem>
          <ElDescriptionsItem label="用户">
            {{ currentAppeal.user?.nickname || currentAppeal.user?.username || '#' + currentAppeal.user_id }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="申诉类型">
            {{ appealTypeLabel(currentAppeal.type) }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="状态">
            <StatusTag :dict="appealStatusDict" :value="currentAppeal.status" />
          </ElDescriptionsItem>
          <ElDescriptionsItem label="联系方式">
            <span class="num">{{ currentAppeal.contact }}</span>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="提交时间">
            {{ formatTime(currentAppeal.created_at) }}
          </ElDescriptionsItem>
          <ElDescriptionsItem label="申诉内容" :span="2">
            <div class="appeal-text">{{ currentAppeal.content }}</div>
          </ElDescriptionsItem>
          <ElDescriptionsItem v-if="currentAppeal.reply" label="处理回复" :span="2">
            <div class="appeal-text">{{ currentAppeal.reply }}</div>
          </ElDescriptionsItem>
        </ElDescriptions>

        <!-- 处理回复输入（仅待处理状态） -->
        <div v-if="currentAppeal.status === 0" class="reply-section">
          <div class="reply-label">处理回复</div>
          <ElInput
            v-model="reply"
            type="textarea"
            :rows="3"
            placeholder="请输入处理回复（可选）"
          />
        </div>
      </div>

      <template #footer>
        <div class="dialog-footer">
          <ElButton @click="dialogVisible = false">关闭</ElButton>
          <template v-if="currentAppeal?.status === 0">
            <ElButton
              type="danger"
              :loading="dialogLoading"
              @click="handleProcess(2)"
            >拒绝</ElButton>
            <ElButton
              type="success"
              :loading="dialogLoading"
              @click="handleProcess(1)"
            >通过</ElButton>
          </template>
        </div>
      </template>
    </ElDialog>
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
.content-preview {
  color: var(--text-secondary);
  font-size: 13px;
}
.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
.detail-content {
  padding: 0;
}
.appeal-text {
  white-space: pre-wrap;
  word-break: break-all;
  line-height: 1.6;
  font-size: 14px;
}
.reply-section {
  margin-top: 16px;
}
.reply-label {
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 8px;
  font-weight: 500;
}
.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
