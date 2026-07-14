<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  Plus,
  Edit,
  Delete,
  Search,
  Refresh,
  VideoCamera,
  Upload as UploadIcon,
  Top,
  Bottom,
} from '@element-plus/icons-vue'
import StatusTag from '@/components/StatusTag.vue'
import UploadButton from '@/components/UploadButton.vue'
import {
  listDramas,
  getDrama,
  createDrama,
  updateDrama,
  deleteDrama,
  updateDramaStatus,
  publishDrama,
} from '@/api/drama'
import { listCategories } from '@/api/category'
import { dramaStatusDict, freeDict } from '@/utils/dict'
import { formatTime, formatNumber, formatPrice } from '@/utils/format'
import type {
  Drama,
  DramaQuery,
  Category,
  DramaCreateDTO,
  DramaUpdateDTO,
  DramaPublishDTO,
  PublishEpisodeDTO,
} from '@/types'

const router = useRouter()

// 封面由后端处理：不上传时后端自动从视频截帧，截帧失败用默认占位图
// 此常量仅用于前端列表展示兜底（历史数据 cover_url 可能为空）
const DEFAULT_COVER = 'https://picsum.photos/seed/duanju-default/400/600'

const loading = ref(false)
const list = ref<Drama[]>([])
const total = ref(0)
const categories = ref<Category[]>([])

const query = reactive({
  page: 1,
  size: 20,
  title: '',
  category_id: undefined as number | undefined,
  status: undefined as 0 | 1 | 2 | undefined,
})

// 新增/编辑弹窗
const dialogVisible = ref(false)
const dialogMode = ref<'create' | 'edit'>('create')
const dialogLoading = ref(false)
const formRef = ref<FormInstance>()

const defaultForm = () => ({
  id: 0,
  title: '',
  cover_url: '',
  description: '',
  category_id: undefined as number | undefined,
  tags: '',
  total_episodes: 0,
  status: 0 as 0 | 1 | 2,
  is_free: 1 as 0 | 1,
  price: '0.00',
  episodes: [] as EpisodeRow[],
})
const form = reactive(defaultForm())

const rules: FormRules = {
  title: [{ required: true, message: '请输入短剧标题', trigger: 'blur' }],
}

// 集数列表稳定 key：用自增 id 而非数组下标，删除中间集时避免输入框错位
let episodeKeySeq = 0
type EpisodeRow = PublishEpisodeDTO & { _key: number }
function makeEpisode(no: number): EpisodeRow {
  return {
    episode_no: no,
    title: `第${no}集`,
    video_url: '',
    duration: 0,
    is_free: no <= 3 ? 1 : 0,
    _key: ++episodeKeySeq,
  }
}

// 共用的集数添加/删除逻辑，消除 form 与 publishForm 的重复代码
function addEpisodeRow(episodes: EpisodeRow[]) {
  const nextNo = episodes.length + 1
  episodes.push(makeEpisode(nextNo))
}

function removeEpisodeRow(episodes: EpisodeRow[], idx: number) {
  episodes.splice(idx, 1)
  episodes.forEach((e, i) => (e.episode_no = i + 1))
}

// 发布弹窗
const publishVisible = ref(false)
const publishLoading = ref(false)
const publishFormRef = ref<FormInstance>()
const publishForm = reactive({
  title: '',
  cover_url: '',
  description: '',
  category_id: undefined as number | undefined,
  tags: '',
  total_episodes: 0,
  is_free: 1 as 0 | 1,
  price: '0.00',
  episodes: [makeEpisode(1)] as EpisodeRow[],
})

const publishRules: FormRules = {
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
}

const categoryMap = computed(() => {
  const m: Record<number, string> = {}
  categories.value.forEach((c) => (m[c.id] = c.name))
  return m
})

async function load() {
  loading.value = true
  try {
    const params: DramaQuery = { page: query.page, size: query.size }
    if (query.title) params.title = query.title
    if (query.category_id !== undefined) params.category_id = query.category_id
    if (query.status !== undefined) params.status = query.status
    const res = await listDramas(params)
    list.value = res.list || []
    total.value = res.total
  } catch (e) {
    console.error('加载短剧列表失败:', e)
  } finally {
    loading.value = false
  }
}

async function loadCategories() {
  try {
    categories.value = (await listCategories()) || []
  } catch (e) {
    console.error('加载分类列表失败:', e)
  }
}

function onSearch() {
  query.page = 1
  load()
}

function onReset() {
  query.title = ''
  query.category_id = undefined
  query.status = undefined
  query.page = 1
  load()
}

function openCreate() {
  dialogMode.value = 'create'
  Object.assign(form, defaultForm())
  form.episodes = [makeEpisode(1)]
  dialogVisible.value = true
}

function addFormEpisode() {
  addEpisodeRow(form.episodes)
}

function removeFormEpisode(idx: number) {
  removeEpisodeRow(form.episodes, idx)
}

async function openEdit(row: Drama) {
  dialogMode.value = 'edit'
  try {
    const detail = await getDrama(row.id)
    Object.assign(form, {
      id: detail.id,
      title: detail.title,
      cover_url: detail.cover_url || '',
      description: detail.description || '',
      category_id: detail.category_id || undefined,
      tags: detail.tags || '',
      total_episodes: detail.total_episodes || 0,
      status: detail.status,
      is_free: detail.is_free,
      price: detail.price || '0.00',
    })
    dialogVisible.value = true
  } catch (e) {
    console.error('获取短剧详情失败:', e)
  }
}

async function submit() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    dialogLoading.value = true
    try {
      if (dialogMode.value === 'create') {
        // 如果有集数视频，使用批量发布 API 一步创建短剧+集数
        const validEpisodes = form.episodes.filter((e) => e.video_url)
        if (validEpisodes.length > 0) {
          const body: DramaPublishDTO = {
            title: form.title,
            cover_url: form.cover_url || '',
            description: form.description || undefined,
            category_id: form.category_id ?? null,
            tags: form.tags || undefined,
            total_episodes: validEpisodes.length,
            is_free: form.is_free,
            price: form.is_free === 1 ? '0' : form.price,
            episodes: validEpisodes.map((e) => ({
              episode_no: e.episode_no,
              title: e.title || `第${e.episode_no}集`,
              video_url: e.video_url,
              duration: e.duration || 0,
              is_free: e.is_free,
            })),
          }
          const drama = await publishDrama(body)
          ElMessage.success(`创建成功,共 ${drama.total_episodes || validEpisodes.length} 集`)
        } else {
          // 无视频 → 仅创建短剧基本信息
          const body: DramaCreateDTO = {
            title: form.title,
            cover_url: form.cover_url || '',
            description: form.description || undefined,
            category_id: form.category_id ?? null,
            tags: form.tags || undefined,
            total_episodes: form.total_episodes || 0,
            status: form.status,
            is_free: form.is_free,
            price: form.is_free === 1 ? '0' : form.price,
          }
          await createDrama(body)
          ElMessage.success('创建成功,后续可通过「集数」按钮添加视频')
        }
      } else {
        const body: DramaUpdateDTO = {
          title: form.title,
          cover_url: form.cover_url,
          description: form.description,
          category_id: form.category_id ?? null,
          tags: form.tags,
          total_episodes: form.total_episodes,
          status: form.status,
          is_free: form.is_free,
          price: form.is_free === 1 ? '0' : form.price,
        }
        await updateDrama(form.id, body)
        ElMessage.success('更新成功')
      }
      dialogVisible.value = false
      load()
    } catch (e) {
      console.error('提交短剧失败:', e)
    } finally {
      dialogLoading.value = false
    }
  })
}

async function toggleStatus(row: Drama, target: 0 | 1 | 2) {
  const actionMap = { 0: '下架为未发布', 1: '发布', 2: '下架' }
  try {
    await ElMessageBox.confirm(`确定${actionMap[target]}短剧「${row.title}」?`, '提示', {
      type: 'warning',
    })
    await updateDramaStatus(row.id, target)
    ElMessage.success('操作成功')
    load()
  } catch (e) {
    if (e !== 'cancel') {
      console.error('更新短剧状态失败:', e)
    }
  }
}

async function handleDelete(row: Drama) {
  try {
    await ElMessageBox.confirm(
      `确定删除短剧「${row.title}」?关联集数将一并删除,不可恢复`,
      '危险操作',
      { type: 'error', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger' },
    )
    await deleteDrama(row.id)
    ElMessage.success('删除成功')
    if (list.value.length === 1 && query.page > 1) query.page--
    load()
  } catch (e) {
    if (e !== 'cancel') {
      console.error('删除短剧失败:', e)
    }
  }
}

function goEpisodes(row: Drama) {
  router.push(`/dramas/${row.id}/episodes?title=${encodeURIComponent(row.title)}`)
}

// 发布弹窗
function openPublish() {
  Object.assign(publishForm, {
    title: '',
    cover_url: '',
    description: '',
    category_id: undefined,
    tags: '',
    total_episodes: 0,
    is_free: 1,
    price: '0.00',
    episodes: [makeEpisode(1)],
  })
  publishVisible.value = true
}

function addEpisode() {
  addEpisodeRow(publishForm.episodes)
}

function removeEpisode(idx: number) {
  removeEpisodeRow(publishForm.episodes, idx)
}

async function submitPublish() {
  if (!publishFormRef.value) return
  await publishFormRef.value.validate(async (valid) => {
    if (!valid) return
    const invalid = publishForm.episodes.find((e) => !e.video_url)
    if (invalid) {
      ElMessage.error(`第 ${invalid.episode_no} 集未上传视频`)
      return
    }
    publishLoading.value = true
    try {
      const body: DramaPublishDTO = {
        title: publishForm.title,
        cover_url: publishForm.cover_url || '',
        description: publishForm.description || undefined,
        category_id: publishForm.category_id ?? null,
        tags: publishForm.tags || undefined,
        total_episodes: publishForm.episodes.length,
        is_free: publishForm.is_free,
        price: publishForm.is_free === 1 ? '0' : publishForm.price,
        episodes: publishForm.episodes.map((e) => ({
          episode_no: e.episode_no,
          title: e.title || `第${e.episode_no}集`,
          video_url: e.video_url,
          duration: e.duration || 0,
          is_free: e.is_free,
        })),
      }
      const drama = await publishDrama(body)
      ElMessage.success(`发布成功,共 ${drama.total_episodes || body.episodes.length} 集`)
      publishVisible.value = false
      load()
    } catch (e) {
      console.error('发布短剧失败:', e)
    } finally {
      publishLoading.value = false
    }
  })
}

onMounted(() => {
  loadCategories()
  load()
})
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>短剧管理</h2>
      <p>管理短剧内容、状态及发布</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElInput
          v-model="query.title"
          placeholder="搜索标题"
          clearable
          :prefix-icon="Search"
          @keyup.enter="onSearch"
          @clear="onSearch"
        />
        <ElSelect
          v-model="query.category_id"
          placeholder="选择分类"
          clearable
          style="width: 160px"
          @change="onSearch"
        >
          <ElOption v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
        </ElSelect>
        <ElSelect
          v-model="query.status"
          placeholder="选择状态"
          clearable
          style="width: 140px"
          @change="onSearch"
        >
          <ElOption label="未发布" :value="0" />
          <ElOption label="已发布" :value="1" />
          <ElOption label="已下架" :value="2" />
        </ElSelect>
        <ElButton :icon="Search" type="primary" @click="onSearch">搜索</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
        <div class="toolbar-spacer" />
        <ElButton type="primary" :icon="UploadIcon" @click="openPublish">批量发布</ElButton>
        <ElButton type="primary" :icon="Plus" @click="openCreate">新增短剧</ElButton>
      </div>

      <ElTable :data="list" stripe style="width: 100%">
        <ElTableColumn prop="id" label="ID" width="70" />
        <ElTableColumn label="封面" width="80">
          <template #default="{ row }">
            <img :src="row.cover_url || DEFAULT_COVER" class="table-cover" />
          </template>
        </ElTableColumn>
        <ElTableColumn prop="title" label="标题" min-width="160" show-overflow-tooltip />
        <ElTableColumn label="分类" width="100">
          <template #default="{ row }">
            {{ row.category?.name || (row.category_id ? categoryMap[row.category_id] : '-') }}
          </template>
        </ElTableColumn>
        <ElTableColumn prop="total_episodes" label="集数" width="80">
          <template #default="{ row }">
            <span class="num">{{ row.total_episodes }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="播放" width="100">
          <template #default="{ row }">
            <span class="num">{{ formatNumber(row.play_count) }}</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="免费" width="80">
          <template #default="{ row }">
            <StatusTag :dict="freeDict" :value="row.is_free" />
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
        <ElTableColumn label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <ElButton text type="primary" :icon="VideoCamera" @click="goEpisodes(row as Drama)">集数</ElButton>
            <ElButton text type="primary" :icon="Edit" @click="openEdit(row as Drama)">编辑</ElButton>
            <ElButton
              v-if="row.status !== 1"
              text
              type="primary"
              :icon="Top"
              @click="toggleStatus(row as Drama, 1)"
            >上架</ElButton>
            <ElButton
              v-else
              text
              :icon="Bottom"
              @click="toggleStatus(row as Drama, 2)"
            >下架</ElButton>
            <ElButton text type="danger" :icon="Delete" @click="handleDelete(row as Drama)">删除</ElButton>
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

    <!-- 新增/编辑 -->
    <ElDialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增短剧' : '编辑短剧'"
      width="640px"
      destroy-on-close
    >
      <ElForm
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="100px"
        label-position="right"
      >
        <ElFormItem label="标题" prop="title">
          <ElInput v-model="form.title" placeholder="请输入短剧标题" />
        </ElFormItem>
        <ElFormItem label="封面">
          <UploadButton v-model="form.cover_url" type="image" button-text="上传封面" />
          <div class="cover-tip">不上传将自动使用默认封面</div>
          <ElInput
            v-model="form.cover_url"
            placeholder="或粘贴封面 URL"
            style="margin-top: 8px"
          />
        </ElFormItem>
        <ElFormItem label="分类">
          <ElSelect v-model="form.category_id" placeholder="选择分类" clearable style="width: 100%">
            <ElOption v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput
            v-model="form.description"
            type="textarea"
            :rows="3"
            placeholder="短剧简介"
          />
        </ElFormItem>
        <ElFormItem label="标签">
          <ElInput v-model="form.tags" placeholder="多个标签用逗号分隔" />
        </ElFormItem>
        <ElFormItem label="总集数">
          <ElInputNumber v-model="form.total_episodes" :min="0" :max="9999" />
        </ElFormItem>
        <ElFormItem label="是否免费">
          <ElRadioGroup v-model="form.is_free">
            <ElRadio :value="1">免费</ElRadio>
            <ElRadio :value="0">付费</ElRadio>
          </ElRadioGroup>
        </ElFormItem>
        <ElFormItem v-if="form.is_free === 0" label="价格">
          <ElInput v-model="form.price" placeholder="如 9.90">
            <template #append>元</template>
          </ElInput>
        </ElFormItem>
        <ElFormItem label="状态">
          <ElRadioGroup v-model="form.status">
            <ElRadio :value="0">未发布</ElRadio>
            <ElRadio :value="1">已发布</ElRadio>
            <ElRadio :value="2">已下架</ElRadio>
          </ElRadioGroup>
        </ElFormItem>

        <!-- 创建模式下可直接添加集数+视频 -->
        <ElFormItem v-if="dialogMode === 'create'" label="集数视频">
          <div class="form-episodes">
            <div
              v-for="(ep, idx) in form.episodes"
              :key="ep._key"
              class="form-ep-row"
            >
              <span class="form-ep-no">第{{ ep.episode_no }}集</span>
              <ElInput v-model="ep.title" placeholder="集标题" style="width: 120px" />
              <UploadButton
                v-model="ep.video_url"
                type="video"
                button-text="上传视频"
              />
              <ElInputNumber
                v-model="ep.duration"
                :min="0"
                placeholder="时长"
                style="width: 110px"
              />
              <ElButton
                type="danger"
                link
                :icon="Delete"
                :disabled="form.episodes.length <= 1"
                @click="removeFormEpisode(idx)"
              />
            </div>
            <ElButton type="primary" link :icon="Plus" @click="addFormEpisode">添加一集</ElButton>
            <div class="form-ep-tip">上传视频后创建将自动生成集数;留空则仅创建短剧基本信息</div>
          </div>
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="dialogLoading" @click="submit">
          {{ dialogMode === 'create' ? '创建' : '保存' }}
        </ElButton>
      </template>
    </ElDialog>

    <!-- 批量发布 -->
    <ElDialog
      v-model="publishVisible"
      title="批量发布短剧 + 集数"
      width="820px"
      destroy-on-close
    >
      <ElForm
        ref="publishFormRef"
        :model="publishForm"
        :rules="publishRules"
        label-width="100px"
        label-position="right"
      >
        <div class="publish-section">
          <div class="section-title">短剧信息</div>
          <ElFormItem label="标题" prop="title">
            <ElInput v-model="publishForm.title" placeholder="请输入短剧标题" />
          </ElFormItem>
          <ElFormItem label="封面">
            <UploadButton v-model="publishForm.cover_url" type="image" button-text="上传封面" />
          </ElFormItem>
          <ElFormItem label="分类">
            <ElSelect
              v-model="publishForm.category_id"
              placeholder="选择分类"
              clearable
              style="width: 100%"
            >
              <ElOption v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
            </ElSelect>
          </ElFormItem>
          <ElFormItem label="描述">
            <ElInput v-model="publishForm.description" type="textarea" :rows="2" />
          </ElFormItem>
          <ElFormItem label="标签">
            <ElInput v-model="publishForm.tags" placeholder="多个标签用逗号分隔" />
          </ElFormItem>
          <ElFormItem label="是否免费">
            <ElRadioGroup v-model="publishForm.is_free">
              <ElRadio :value="1">免费</ElRadio>
              <ElRadio :value="0">付费</ElRadio>
            </ElRadioGroup>
          </ElFormItem>
          <ElFormItem v-if="publishForm.is_free === 0" label="价格">
            <ElInput v-model="publishForm.price" placeholder="如 9.90">
              <template #append>元</template>
            </ElInput>
          </ElFormItem>
        </div>

        <div class="publish-section">
          <div class="section-title">
            <span>集数列表 ({{ publishForm.episodes.length }} 集)</span>
            <ElButton type="primary" link :icon="Plus" @click="addEpisode">添加一集</ElButton>
          </div>
          <div
            v-for="(ep, idx) in publishForm.episodes"
            :key="ep._key"
            class="episode-row"
          >
            <div class="ep-no">第{{ ep.episode_no }}集</div>
            <div class="ep-fields">
              <ElInput v-model="ep.title" placeholder="集标题" style="flex: 1" />
              <UploadButton
                v-model="ep.video_url"
                type="video"
                button-text="上传视频"
              />
              <ElInputNumber
                v-model="ep.duration"
                :min="0"
                placeholder="时长(秒)"
                style="width: 130px"
              />
              <ElSelect v-model="ep.is_free" style="width: 100px">
                <ElOption label="免费" :value="1" />
                <ElOption label="付费" :value="0" />
              </ElSelect>
              <ElButton
                type="danger"
                link
                :icon="Delete"
                :disabled="publishForm.episodes.length <= 1"
                @click="removeEpisode(idx)"
              />
            </div>
          </div>
        </div>
      </ElForm>
      <template #footer>
        <ElButton @click="publishVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="publishLoading" @click="submitPublish">
          一键发布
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
  }
  p {
    margin: 0;
    font-size: 13px;
    color: var(--text-secondary);
  }
}

.cover-placeholder {
  width: 60px;
  height: 80px;
  background: #f0f2f5;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #cbd5e1;
  font-size: 12px;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.form-episodes {
  width: 100%;
}
.form-ep-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}
.form-ep-no {
  font-size: 13px;
  font-weight: 500;
  width: 50px;
  flex-shrink: 0;
}
.form-ep-tip {
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 4px;
}
.cover-tip {
  font-size: 11px;
  color: var(--text-secondary);
  margin-top: 6px;
}

.publish-section {
  margin-bottom: 24px;
  &:last-child {
    margin-bottom: 0;
  }
}

.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-color-light);
}

.episode-row {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px;
  background: var(--content-bg);
  border-radius: 8px;
  margin-bottom: 8px;

  .ep-no {
    width: 60px;
    font-size: 13px;
    font-weight: 500;
    color: var(--text-primary);
    padding-top: 8px;
    flex-shrink: 0;
  }
  .ep-fields {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
}
</style>
