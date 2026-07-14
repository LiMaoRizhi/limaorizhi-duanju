<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Refresh, Edit, Delete, View, UserFilled, Coin } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import { listUsers, getUserDetail, createUser, updateUser, deleteUser } from '@/api/user'
import { adjustUserDiamonds } from '@/api/diamond'
import { genderDict, userStatusDict } from '@/utils/dict'
import { formatTime } from '@/utils/format'
import type { User, UserDetail, AdminUserCreateDTO, AdminUserUpdateDTO } from '@/types'

const loading = ref(false)
const list = ref<User[]>([])
const total = ref(0)
const query = reactive({
  page: 1,
  size: 20,
  keyword: '',
})

const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const dialogLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: 0,
  email: '',
  password: '',
  nickname: '',
  phone: '',
  gender: 0 as 0 | 1 | 2,
  status: 1 as 0 | 1,
})
const form = reactive(defaultForm())

// 密码：新增时必填，编辑时留空表示不修改
// 与后端 ValidatePasswordComplexity 保持一致：长度>=8，必须包含字母和数字
const passwordValidator = (_rule: unknown, value: string, callback: (e?: Error) => void) => {
  if (!value) {
    callback()
    return
  }
  if (value.length < 8) {
    callback(new Error('密码至少 8 位'))
    return
  }
  if (!/[a-zA-Z]/.test(value) || !/[0-9]/.test(value)) {
    callback(new Error('密码必须包含字母和数字'))
    return
  }
  callback()
}

const rules = computed<FormRules>(() => ({
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: 'blur' },
  ],
  password:
    dialogMode.value === 'create'
      ? [
          { required: true, message: '请输入密码', trigger: 'blur' },
          { validator: passwordValidator, trigger: 'blur' },
        ]
      : [{ validator: passwordValidator, trigger: 'blur' }],
}))

async function load() {
  loading.value = true
  try {
    const res = await listUsers({ page: query.page, size: query.size, keyword: query.keyword || undefined })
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
  query.keyword = ''
  query.page = 1
  load()
}

function openCreate() {
  dialogMode.value = 'create'
  Object.assign(form, defaultForm())
  dialogVisible.value = true
}

function openEdit(row: User) {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: row.id,
    email: row.email || '',
    password: '',
    nickname: row.nickname || '',
    phone: row.phone || '',
    gender: row.gender,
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
        const body: AdminUserCreateDTO = {
          email: form.email,
          password: form.password,
          nickname: form.nickname || undefined,
          phone: form.phone || undefined,
          gender: form.gender,
          status: form.status,
        }
        await createUser(body)
        ElMessage.success('创建成功')
      } else {
        const body: AdminUserUpdateDTO = {
          nickname: form.nickname || undefined,
          phone: form.phone || undefined,
          gender: form.gender,
          status: form.status,
        }
        if (form.password) {
          body.password = form.password
        }
        await updateUser(form.id, body)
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

async function toggleStatus(row: User) {
  const newStatus: 0 | 1 = row.status === 1 ? 0 : 1
  const action = newStatus === 1 ? '启用' : '禁用'
  try {
    await ElMessageBox.confirm(`确定${action}用户 ${row.nickname || row.username} 吗?`, '提示', {
      type: 'warning',
    })
    await updateUser(row.id, { status: newStatus })
    ElMessage.success(`${action}成功`)
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // ignore
    }
  }
}

async function handleDelete(row: User) {
  try {
    await ElMessageBox.confirm(
      `确定删除用户 ${row.nickname || row.username}?此操作不可恢复`,
      '危险操作',
      { type: 'error', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger' },
    )
    await deleteUser(row.id)
    ElMessage.success('删除成功')
    if (list.value.length === 1 && query.page > 1) {
      query.page--
    }
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // ignore
    }
  }
}

// 用户详情弹窗
const detailVisible = ref(false)
const detailLoading = ref(false)
const detailData = ref<UserDetail | null>(null)

async function openDetail(row: User) {
  detailVisible.value = true
  detailLoading.value = true
  detailData.value = null
  try {
    detailData.value = await getUserDetail(row.id)
  } catch {
    // ignore
  } finally {
    detailLoading.value = false
  }
}

onMounted(load)

// 钻石调整弹窗
const adjustVisible = ref(false)
const adjustLoading = ref(false)
const adjustUser = ref<User | null>(null)
const adjustForm = reactive({
  amount: 0,
  remark: '',
})

function openAdjustDiamond(row: User) {
  adjustUser.value = row
  adjustForm.amount = 0
  adjustForm.remark = ''
  adjustVisible.value = true
}

async function submitAdjust() {
  if (!adjustUser.value) return
  if (adjustForm.amount === 0) {
    ElMessage.warning('调整数量不能为0')
    return
  }
  if (!adjustForm.remark.trim()) {
    ElMessage.warning('请填写调整原因')
    return
  }
  adjustLoading.value = true
  try {
    await adjustUserDiamonds(adjustUser.value.id, {
      amount: adjustForm.amount,
      remark: adjustForm.remark.trim(),
    })
    ElMessage.success('钻石调整成功')
    adjustVisible.value = false
    load()
  } catch {
    // ignore
  } finally {
    adjustLoading.value = false
  }
}
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>用户管理</h2>
      <p>管理平台注册用户</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElInput
          v-model="query.keyword"
          placeholder="搜索用户名/邮箱/昵称"
          clearable
          :prefix-icon="Search"
          @keyup.enter="onSearch"
          @clear="onSearch"
        />
        <ElButton :icon="Search" type="primary" @click="onSearch">搜索</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
        <div class="toolbar-spacer" />
        <ElButton type="primary" :icon="Plus" @click="openCreate">新增用户</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn label="头像" width="64">
          <template #default="{ row }">
            <ElAvatar
              v-if="row.avatar"
              :size="36"
              :src="row.avatar"
              shape="circle"
            />
            <ElAvatar v-else :size="36" shape="circle" :icon="UserFilled" />
          </template>
        </ElTableColumn>
        <ElTableColumn label="用户名" min-width="120" show-overflow-tooltip>
          <template #default="{ row }">
            <span class="num">{{ row.username }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="email" label="邮箱" min-width="180" show-overflow-tooltip />
        <ElTableColumn prop="nickname" label="昵称" min-width="120" show-overflow-tooltip />
        <ElTableColumn label="钻石" width="100">
          <template #default="{ row }">
            <span class="diamond-value num">{{ row.diamonds }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="phone" label="手机号" width="130" />
        <ElTableColumn label="性别" width="80">
          <template #default="{ row }">
            <StatusTag :dict="genderDict" :value="row.gender" />
          </template>
        </ElTableColumn>
        <ElTableColumn label="状态" width="100">
          <template #default="{ row }">
            <ElSwitch
              :model-value="row.status === 1"
              @change="toggleStatus(row as User)"
              active-text="正常"
              inactive-text="禁用"
              inline-prompt
            />
          </template>
        </ElTableColumn>
        <ElTableColumn label="注册时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <ElButton text type="primary" :icon="View" @click="openDetail(row as User)">详情</ElButton>
            <ElButton text type="primary" :icon="Edit" @click="openEdit(row as User)">编辑</ElButton>
            <ElButton text type="warning" :icon="Coin" @click="openAdjustDiamond(row as User)">钻石</ElButton>
            <ElButton text type="danger" :icon="Delete" @click="handleDelete(row as User)">删除</ElButton>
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

    <ElDialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增用户' : '编辑用户'"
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
        <ElFormItem label="邮箱" prop="email">
          <ElInput v-model="form.email" placeholder="请输入邮箱" :disabled="dialogMode === 'edit'" />
        </ElFormItem>
        <ElFormItem label="密码" prop="password">
          <ElInput
            v-model="form.password"
            type="password"
            show-password
            :placeholder="dialogMode === 'edit' ? '留空表示不修改密码' : '请输入密码(至少 8 位,含字母和数字)'"
          />
        </ElFormItem>
        <ElFormItem label="昵称">
          <ElInput v-model="form.nickname" placeholder="请输入昵称" />
        </ElFormItem>
        <ElFormItem label="手机号">
          <ElInput v-model="form.phone" placeholder="请输入手机号" />
        </ElFormItem>
        <ElFormItem label="性别">
          <ElRadioGroup v-model="form.gender">
            <ElRadio :value="0">未知</ElRadio>
            <ElRadio :value="1">男</ElRadio>
            <ElRadio :value="2">女</ElRadio>
          </ElRadioGroup>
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

        <!-- 用户详情弹窗 -->
    <ElDialog
      v-model="detailVisible"
      title="用户详情"
      width="560px"
    >
      <div v-loading="detailLoading">
        <div v-if="detailData" class="detail-avatar-row">
          <ElAvatar
            v-if="detailData.avatar"
            :size="64"
            :src="detailData.avatar"
            shape="circle"
          />
          <ElAvatar v-else :size="64" shape="circle" :icon="UserFilled" />
          <div class="detail-avatar-name">{{ detailData.nickname || detailData.username }}</div>
        </div>

        <ElDescriptions v-if="detailData" :column="2" border>
          <ElDescriptionsItem label="ID">{{ detailData.id }}</ElDescriptionsItem>
          <ElDescriptionsItem label="用户名">{{ detailData.username }}</ElDescriptionsItem>
          <ElDescriptionsItem label="邮箱">{{ detailData.email || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="昵称">{{ detailData.nickname || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="手机号">{{ detailData.phone || '-' }}</ElDescriptionsItem>
          <ElDescriptionsItem label="性别">
            <StatusTag :dict="genderDict" :value="detailData.gender" />
          </ElDescriptionsItem>
          <ElDescriptionsItem label="状态">
            <StatusTag :dict="userStatusDict" :value="detailData.status" />
          </ElDescriptionsItem>
          <ElDescriptionsItem label="钻石余额">
            <span class="diamond-value num">{{ detailData.diamonds }}</span>
          </ElDescriptionsItem>
          <ElDescriptionsItem label="注册时间">{{ formatTime(detailData.created_at) }}</ElDescriptionsItem>
        </ElDescriptions>

        <!-- 活动统计 -->
        <div v-if="detailData" class="activity-grid">
          <div class="activity-item">
            <div class="ai-value num">{{ detailData.like_count }}</div>
            <div class="ai-label">点赞</div>
          </div>
          <div class="activity-item">
            <div class="ai-value num">{{ detailData.collect_count }}</div>
            <div class="ai-label">收藏</div>
          </div>
          <div class="activity-item">
            <div class="ai-value num">{{ detailData.history_count }}</div>
            <div class="ai-label">播放历史</div>
          </div>
          <div class="activity-item">
            <div class="ai-value num">{{ detailData.follow_count }}</div>
            <div class="ai-label">关注</div>
          </div>
          <div class="activity-item">
            <div class="ai-value num">{{ detailData.fans_count }}</div>
            <div class="ai-label">粉丝</div>
          </div>
          <div class="activity-item">
            <div class="ai-value num" :class="{ 'text-warn': detailData.appeal_count > 0 }">{{ detailData.appeal_count }}</div>
            <div class="ai-label">申诉</div>
          </div>
        </div>
      </div>
      <template #footer>
        <ElButton @click="detailVisible = false">关闭</ElButton>
      </template>
    </ElDialog>

    <!-- 钻石调整弹窗 -->
    <ElDialog
      v-model="adjustVisible"
      title="调整用户钻石"
      width="460px"
      destroy-on-close
    >
      <div v-if="adjustUser" style="margin-bottom: 16px">
        <span>用户：{{ adjustUser.nickname || adjustUser.username }}</span>
        <span style="margin-left: 16px">当前余额：</span>
        <span class="diamond-value num">{{ adjustUser.diamonds }}</span>
      </div>
      <ElForm label-width="80px" label-position="right">
        <ElFormItem label="调整数量">
          <ElInputNumber
            v-model="adjustForm.amount"
            :step="1"
            :min="-100000"
            :max="100000"
            controls-position="right"
            style="width: 200px"
          />
          <span style="margin-left: 12px; font-size: 13px; color: var(--text-secondary)">
            正数=增加，负数=扣除
          </span>
        </ElFormItem>
        <ElFormItem label="调整原因">
          <ElInput
            v-model="adjustForm.remark"
            type="textarea"
            :rows="3"
            placeholder="请填写调整原因（如活动补偿、用户申诉等）"
            maxlength="100"
            show-word-limit
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="adjustVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="adjustLoading" @click="submitAdjust">确认调整</ElButton>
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
.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
.detail-avatar-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--border-color-lighter, #ebeef5);
}
.detail-avatar-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}
.activity-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-top: 20px;
}
.activity-item {
  background: rgba(59, 130, 246, 0.06);
  border-radius: 10px;
  padding: 16px;
  text-align: center;
  border: 1px solid rgba(59, 130, 246, 0.1);
}
.ai-value {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
  line-height: 1.2;
}
.ai-value.text-warn {
  color: #f59e0b;
}
.ai-label {
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 4px;
}
.diamond-value {
  color: #2563eb;
  font-weight: 700;
}
</style>
