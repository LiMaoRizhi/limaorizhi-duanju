<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Edit, Delete, ArrowLeft, VideoPlay } from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import UploadButton from '@/components/UploadButton.vue'
import { listEpisodes, createEpisode, updateEpisode, deleteEpisode } from '@/api/episode'
import { freeDict } from '@/utils/dict'
import { formatTime, formatDuration } from '@/utils/format'
import type { Episode, EpisodeCreateDTO, EpisodeUpdateDTO } from '@/types'

const route = useRoute()
const router = useRouter()

const dramaId = computed(() => Number(route.params.id))
const dramaTitle = computed(() => (route.query.title as string) || '')

const loading = ref(false)
const list = ref<Episode[]>([])

const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const dialogLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: 0,
  episode_no: 1,
  title: '',
  video_url: '',
  duration: 0,
  is_free: 1 as 0 | 1,
})
const form = reactive(defaultForm())

const rules: FormRules = {
  episode_no: [{ required: true, message: '请输入集号', trigger: 'blur' }],
  video_url: [{ required: true, message: '请上传或填写视频 URL', trigger: 'blur' }],
}

async function load() {
  loading.value = true
  try {
    const res = await listEpisodes(dramaId.value)
    list.value = (res || []).slice().sort((a, b) => a.episode_no - b.episode_no)
  } catch {
    // ignore
  } finally {
    loading.value = false
  }
}

function back() {
  router.push('/dramas')
}

function openCreate() {
  dialogMode.value = 'create'
  const nextNo = list.value.length > 0 ? Math.max(...list.value.map((e) => e.episode_no)) + 1 : 1
  Object.assign(form, { ...defaultForm(), episode_no: nextNo, title: `第${nextNo}集` })
  dialogVisible.value = true
}

function openEdit(row: Episode) {
  dialogMode.value = 'edit'
  Object.assign(form, {
    id: row.id,
    episode_no: row.episode_no,
    title: row.title || '',
    video_url: row.video_url || '',
    duration: row.duration || 0,
    is_free: row.is_free,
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
        const body: EpisodeCreateDTO = {
          drama_id: dramaId.value,
          episode_no: form.episode_no,
          title: form.title || undefined,
          video_url: form.video_url,
          duration: form.duration || 0,
          is_free: form.is_free,
        }
        await createEpisode(body)
        ElMessage.success('创建成功')
      } else {
        const body: EpisodeUpdateDTO = {
          episode_no: form.episode_no,
          title: form.title || undefined,
          video_url: form.video_url,
          duration: form.duration || 0,
          is_free: form.is_free,
        }
        await updateEpisode(form.id, body)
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

async function handleDelete(row: Episode) {
  try {
    await ElMessageBox.confirm(
      `确定删除第 ${row.episode_no} 集「${row.title || ''}」?`,
      '危险操作',
      { type: 'error', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger' },
    )
    await deleteEpisode(row.id)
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
      <div class="header-row">
        <div>
          <h2>
            <ElButton text :icon="ArrowLeft" @click="back" />
            集数管理
          </h2>
          <p v-if="dramaTitle">短剧:{{ dramaTitle }}(ID: {{ dramaId }})</p>
        </div>
        <ElButton type="primary" :icon="Plus" @click="openCreate">新增集数</ElButton>
      </div>
    </div>

    <div class="page-card">
      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="episode_no" label="集号" width="80">
          <template #default="{ row }">
            <span class="num" style="font-weight: 600">{{ row.episode_no }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn prop="title" label="标题" min-width="160" show-overflow-tooltip />
        <ElTableColumn label="视频" min-width="220">
          <template #default="{ row }">
            <a v-if="row.video_url" :href="row.video_url" target="_blank" class="video-link">
              <ElIcon><VideoPlay /></ElIcon>
              <span class="num">{{ row.video_url }}</span>
            </a>
            <span v-else style="color: var(--text-secondary)">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="时长" width="120">
          <template #default="{ row }">
            <span class="num">{{ formatDuration(row.duration) }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="免费" width="90">
          <template #default="{ row }">
            <StatusTag :dict="freeDict" :value="row.is_free" />
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </ElTableColumn>
        <ElTableColumn label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <ElButton text type="primary" :icon="Edit" @click="openEdit(row as Episode)">编辑</ElButton>
            <ElButton text type="danger" :icon="Delete" @click="handleDelete(row as Episode)">删除</ElButton>
          </template>
        </ElTableColumn>
      </ElTable>
    </div>

    <ElDialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增集数' : '编辑集数'"
      width="560px"
      destroy-on-close
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="100px" label-position="right">
        <ElFormItem label="集号" prop="episode_no">
          <ElInputNumber v-model="form.episode_no" :min="1" :max="9999" />
        </ElFormItem>
        <ElFormItem label="标题">
          <ElInput v-model="form.title" placeholder="如:第1集" />
        </ElFormItem>
        <ElFormItem label="视频" prop="video_url">
          <UploadButton v-model="form.video_url" type="video" button-text="上传视频" />
          <ElInput
            v-model="form.video_url"
            placeholder="或粘贴视频 URL"
            style="margin-top: 8px"
          />
        </ElFormItem>
        <ElFormItem label="时长(秒)">
          <ElInputNumber v-model="form.duration" :min="0" :max="86400" />
        </ElFormItem>
        <ElFormItem label="是否免费">
          <ElRadioGroup v-model="form.is_free">
            <ElRadio :value="1">免费</ElRadio>
            <ElRadio :value="0">付费</ElRadio>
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

<style scoped lang="scss">
.page-header {
  margin-bottom: 20px;
  h2 {
    margin: 0 0 4px 0;
    font-size: 20px;
    font-weight: 600;
    color: var(--text-primary);
    display: flex;
    align-items: center;
    gap: 4px;
  }
  p {
    margin: 0;
    font-size: 13px;
    color: var(--text-secondary);
    padding-left: 32px;
  }
}

.header-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}

.video-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-primary);
  font-size: 12px;
  max-width: 100%;
  .num {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
