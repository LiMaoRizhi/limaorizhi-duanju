<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import { listVIPPlans, createVIPPlan, updateVIPPlan, deleteVIPPlan } from '@/api/vip'
import { formatTime } from '@/utils/format'
import type { VIPPlan, VIPPlanDTO, VIPPlanUpdateDTO } from '@/types'

const loading = ref(false)
const list = ref<VIPPlan[]>([])

const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const dialogLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: 0,
  name: '',
  description: '',
  price: '',
  original_price: '',
  duration: 1,
  duration_type: 'month' as 'day' | 'month' | 'year',
  sort_order: 0,
  status: 1 as 0 | 1,
})
const form = reactive(defaultForm())

const rules: FormRules = {
  name: [{ required: true, message: '请输入套餐名称', trigger: 'blur' }],
  price: [{ required: true, message: '请输入价格', trigger: 'blur' }],
  duration: [{ required: true, message: '请输入时长', trigger: 'blur' }],
  duration_type: [{ required: true, message: '请选择时长类型', trigger: 'change' }],
}

async function load() {
  loading.value = true
  try {
    const res = await listVIPPlans()
    list.value = res || []
  } catch {
    // ignore
  } finally {
    loading.value = false
  }
}

function openCreate() {
  dialogMode.value = 'create'
  Object.assign(form, defaultForm())
  dialogVisible.value = true
}

function openEdit(row: VIPPlan) {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: row.id,
    name: row.name,
    description: row.description || '',
    price: row.price,
    original_price: row.original_price || '',
    duration: row.duration,
    duration_type: row.duration_type,
    sort_order: row.sort_order,
    status: row.status,
  })
  dialogVisible.value = true
}

async function submit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    dialogLoading.value = true
    try {
      if (dialogMode.value === 'create') {
        const body: VIPPlanDTO = {
          name: form.name,
          description: form.description || undefined,
          price: form.price,
          original_price: form.original_price || undefined,
          duration: form.duration,
          duration_type: form.duration_type,
          sort_order: form.sort_order,
          status: form.status,
        }
        await createVIPPlan(body)
        ElMessage.success('创建成功')
      } else {
        const body: VIPPlanUpdateDTO = {
          name: form.name,
          description: form.description || undefined,
          price: form.price,
          original_price: form.original_price || undefined,
          duration: form.duration,
          duration_type: form.duration_type,
          sort_order: form.sort_order,
          status: form.status,
        }
        await updateVIPPlan(form.id, body)
        ElMessage.success('更新成功')
      }
      dialogVisible.value = false
      load()
    } catch {
      // ignore
    } finally {
      dialogLoading.value = false
    }
  })
}

async function toggleStatus(row: VIPPlan) {
  const newStatus: 0 | 1 = row.status === 1 ? 0 : 1
  try {
    await updateVIPPlan(row.id, { status: newStatus })
    ElMessage.success(newStatus === 1 ? '已上架' : '已下架')
    load()
  } catch {
    // ignore
  }
}

async function handleDelete(row: VIPPlan) {
  try {
    await ElMessageBox.confirm(`确定删除套餐「${row.name}」?`, '危险操作', {
      type: 'error',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
    await deleteVIPPlan(row.id)
    ElMessage.success('删除成功')
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // ignore
    }
  }
}

function durationLabel(type: string): string {
  switch (type) {
    case 'day': return '天'
    case 'month': return '月'
    case 'year': return '年'
    default: return ''
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>VIP套餐管理</h2>
      <p>管理会员套餐的价格、时长和上下架状态</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <div class="toolbar-spacer" />
        <ElButton type="primary" :icon="Plus" @click="openCreate">新增套餐</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn prop="name" label="套餐名称" min-width="120">
          <template #default="{ row }">
            <span style="font-weight: 500">{{ row.name }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="description" label="描述" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.description" style="color: var(--text-secondary); font-size: 13px">{{ row.description }}</span>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="价格" width="120">
          <template #default="{ row }">
            <span class="num" style="font-weight: 600; color: #e6532c">¥{{ row.price }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="原价" width="100">
          <template #default="{ row }">
            <span v-if="row.original_price" class="num" style="text-decoration: line-through; color: var(--text-secondary)">¥{{ row.original_price }}</span>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="时长" width="100">
          <template #default="{ row }">
            <span class="num">{{ row.duration }}{{ durationLabel(row.duration_type) }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="sort_order" label="排序" width="80">
          <template #default="{ row }">
            <span class="num">{{ row.sort_order }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="120">
          <template #default="{ row }">
            <ElSwitch
              :model-value="row.status === 1"
              @change="toggleStatus(row as VIPPlan)"
              active-text="上架"
              inactive-text="下架"
              inline-prompt
            />
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <ElButton text type="primary" :icon="Edit" @click="openEdit(row as VIPPlan)">编辑</ElButton>
            <ElButton text type="danger" :icon="Delete" @click="handleDelete(row as VIPPlan)">删除</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </div>

    <ElDialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增套餐' : '编辑套餐'"
      width="520px"
      destroy-on-close
    >
      <ElForm
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="80px"
        label-position="right"
      >
        <ElFormItem label="名称" prop="name">
          <ElInput v-model="form.name" placeholder="如:月度会员" />
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput v-model="form.description" placeholder="套餐描述(可选)" />
        </ElFormItem>
        <ElFormItem label="价格" prop="price">
          <ElInput v-model="form.price" placeholder="如: 9.90">
            <template #prepend>¥</template>
          </ElInput>
        </ElFormItem>
        <ElFormItem label="原价">
          <ElInput v-model="form.original_price" placeholder="如: 19.90 (划线价,可选)">
            <template #prepend>¥</template>
          </ElInput>
        </ElFormItem>
        <ElFormItem label="时长" prop="duration">
          <ElInputNumber v-model="form.duration" :min="1" :max="999" />
        </ElFormItem>
        <ElFormItem label="时长类型" prop="duration_type">
          <ElRadioGroup v-model="form.duration_type">
            <ElRadio value="day">天</ElRadio>
            <ElRadio value="month">月</ElRadio>
            <ElRadio value="year">年</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem label="排序">
          <ElInputNumber v-model="form.sort_order" :min="0" :max="9999" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElRadioGroup v-model="form.status">
            <ElRadio :value="1">上架</ElRadio>
            <ElRadio :value="0">下架</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="dialogLoading" @click="submit">
          {{ dialogMode === 'create' ? '创建' : '保存' }}
        </ElButton>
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
.toolbar-spacer {
  flex: 1;
}
</style>
