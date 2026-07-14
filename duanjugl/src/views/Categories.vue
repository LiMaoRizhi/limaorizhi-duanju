<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Edit, Delete, Search, Refresh } from '@element-plus/icons-vue'
import {
  listCategories,
  createCategory,
  updateCategory,
  deleteCategory,
} from '@/api/category'
import { formatTime } from '@/utils/format'
import type { Category, CategoryDTO } from '@/types'

const loading = ref(false)
const list = ref<Category[]>([])
const keyword = ref('')

const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const dialogLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: 0,
  name: '',
  icon: '',
  sort_order: 0,
  status: 1 as 0 | 1,
})
const form = reactive(defaultForm())

const rules: FormRules = {
  name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }],
}

const filteredList = ref<Category[]>([])

function applyFilter() {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) {
    filteredList.value = [...list.value]
    return
  }
  filteredList.value = list.value.filter(
    (c) => c.name.toLowerCase().includes(kw) || (c.icon || '').toLowerCase().includes(kw),
  )
}

async function load() {
  loading.value = true
  try {
    const res = await listCategories()
    list.value = res || []
    applyFilter()
  } catch {
    // ignore
  } finally {
    loading.value = false
  }
}

function onSearch() {
  applyFilter()
}

function onReset() {
  keyword.value = ''
  applyFilter()
}

function openCreate() {
  dialogMode.value = 'create'
  Object.assign(form, defaultForm())
  dialogVisible.value = true
}

function openEdit(row: Category) {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: row.id,
    name: row.name,
    icon: row.icon || '',
    sort_order: row.sort_order || 0,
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
      const body: CategoryDTO = {
        name: form.name,
        icon: form.icon || undefined,
        sort_order: form.sort_order,
        status: form.status,
      }
      if (dialogMode.value === 'create') {
        await createCategory(body)
        ElMessage.success('创建成功')
      } else {
        await updateCategory(form.id, body)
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

async function toggleStatus(row: Category) {
  const newStatus: 0 | 1 = row.status === 1 ? 0 : 1
  try {
    await updateCategory(row.id, {
      name: row.name,
      icon: row.icon || undefined,
      sort_order: row.sort_order,
      status: newStatus,
    })
    ElMessage.success(newStatus === 1 ? '已启用' : '已禁用')
    load()
  } catch {
    // ignore
  }
}

async function handleDelete(row: Category) {
  try {
    await ElMessageBox.confirm(`确定删除分类「${row.name}」?关联短剧的 category_id 将被置空`, '危险操作', {
      type: 'error',
      confirmButtonText: '删除',
      confirmButtonClass: 'el-button--danger',
    })
    await deleteCategory(row.id)
    ElMessage.success('删除成功')
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // ignore
    }
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>分类管理</h2>
      <p>管理短剧分类,支持排序与启用/禁用</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElInput
          v-model="keyword"
          placeholder="搜索分类名称"
          clearable
          :prefix-icon="Search"
          @keyup.enter="onSearch"
          @clear="onSearch"
        />
        <ElButton :icon="Search" type="primary" @click="onSearch">搜索</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
        <div class="toolbar-spacer" />
        <ElButton type="primary" :icon="Plus" @click="openCreate">新增分类</ElButton>
      </div>

      <ElTable :data="filteredList" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn prop="name" label="分类名称" min-width="160">
          <template #default="{ row }">
            <span style="font-weight: 500">{{ row.name }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="icon" label="图标" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.icon" class="num" style="font-size: 12px; color: var(--text-secondary)">
              {{ row.icon }}
            </span>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="sort_order" label="排序" width="100">
          <template #default="{ row }">
            <span class="num">{{ row.sort_order }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="120">
          <template #default="{ row }">
            <ElSwitch
              :model-value="row.status === 1"
              @change="toggleStatus(row as Category)"
              active-text="正常"
              inactive-text="禁用"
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
            <ElButton text type="primary" :icon="Edit" @click="openEdit(row as Category)">编辑</ElButton>
            <ElButton text type="danger" :icon="Delete" @click="handleDelete(row as Category)">删除</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </div>

    <ElDialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增分类' : '编辑分类'"
      width="480px"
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
          <ElInput v-model="form.name" placeholder="如:都市、甜宠" />
        </ElFormItem>
        <ElFormItem label="图标">
          <ElInput v-model="form.icon" placeholder="图标 URL 或标识(可选)" />
        </ElFormItem>
        <ElFormItem label="排序">
          <ElInputNumber v-model="form.sort_order" :min="0" :max="9999" />
        </ElFormItem>
        <ElFormItem label="状态">
          <ElRadioGroup v-model="form.status">
            <ElRadio :value="1">正常</ElRadio>
            <ElRadio :value="0">禁用</ElRadio>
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
</style>
