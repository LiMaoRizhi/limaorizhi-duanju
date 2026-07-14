<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Check } from '@element-plus/icons-vue'
import { getConfigs, updateConfig } from '@/api/config'
import { formatTime } from '@/utils/format'
import type { SystemConfig } from '@/types'

const loading = ref(false)
const configs = ref<SystemConfig[]>([])
const editingKey = ref<string>('')
const editValue = ref<string>('')

async function load() {
  loading.value = true
  try {
    configs.value = await getConfigs()
  } catch {
    // ignore
  } finally {
    loading.value = false
  }
}

function startEdit(row: SystemConfig) {
  editingKey.value = row.key
  editValue.value = row.value
}

function cancelEdit() {
  editingKey.value = ''
  editValue.value = ''
}

async function saveEdit(row: SystemConfig) {
  if (!editValue.value) {
    ElMessage.warning('配置值不能为空')
    return
  }
  const val = Number(editValue.value)
  if (isNaN(val) || val < 0 || !Number.isInteger(val)) {
    ElMessage.warning('配置值必须为非负整数')
    return
  }
  try {
    await updateConfig({ key: row.key, value: editValue.value })
    ElMessage.success('配置已更新，实时生效')
    editingKey.value = ''
    load()
  } catch {
    // ignore
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>系统配置</h2>
      <p>管理钻石奖励规则等系统级配置，修改后实时生效（无需重启）</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElButton :icon="Refresh" @click="load">刷新</ElButton>
      </div>

      <ElTable :data="configs" stripe style="width: 100%">
        <ElTableColumn prop="key" label="配置键" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="num">{{ row.key }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="remark" label="说明" min-width="200" />
        <ElTableColumn label="当前值" width="140">
          <template #default="{ row }">
            <span v-if="editingKey !== row.key" class="config-value">{{ row.value }}</span>
            <ElInput
              v-else
              v-model="editValue"
              size="small"
              style="width: 100px"
            />
          </template>
        </ElTableColumn>
        <ElTableColumn label="更新时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.updated_at) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <template v-if="editingKey === row.key">
              <ElButton text type="success" :icon="Check" @click="saveEdit(row as SystemConfig)">保存</ElButton>
              <ElButton text @click="cancelEdit">取消</ElButton>
            </template>
            <ElButton v-else text type="primary" @click="startEdit(row as SystemConfig)">编辑</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="config-tips">
        <div class="tip-item">
          <strong>签到奖励 (diamond_checkin_reward)</strong>：用户每次签到获得的钻石数量
        </div>
        <div class="tip-item">
          <strong>VIP兑换价 (diamond_vip_per_day)</strong>：用钻石兑换VIP的天数单价，如 100 = 100钻石换1天
        </div>
        <div class="tip-item">
          <strong>短剧解锁价 (diamond_drama_unlock)</strong>：用钻石永久解锁一部短剧的花费
        </div>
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
.config-value {
  font-size: 16px;
  font-weight: 700;
  color: #2563eb;
}
.config-tips {
  margin-top: 20px;
  padding: 16px;
  background: rgba(59, 130, 246, 0.04);
  border-radius: 10px;
  border: 1px solid rgba(59, 130, 246, 0.08);
}
.tip-item {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 2;
}
.tip-item strong {
  color: var(--text-primary);
}
</style>
