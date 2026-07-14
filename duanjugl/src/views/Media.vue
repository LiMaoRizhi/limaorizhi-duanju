<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { UploadFilled, Delete, CopyDocument, Search, Refresh, VideoCamera } from '@element-plus/icons-vue'
import { listMedia, deleteMedia, uploadCover, uploadVideo } from '@/api/media'
import { listCategories } from '@/api/category'
import { publishDrama } from '@/api/drama'
import { formatTime, formatFileSize } from '@/utils/format'
import type { Media, Category, DramaPublishDTO } from '@/types'
import UploadButton from '@/components/UploadButton.vue'

const router = useRouter()

const loading = ref(false)
const list = ref<Media[]>([])
const total = ref(0)
const query = reactive({
  type: '' as '' | 'image' | 'video',
  page: 1,
  size: 24,
})

const uploading = ref(false)
const fileInputRef = ref<HTMLInputElement>()

const acceptType = computed(() => {
  if (query.type === 'image') return '.jpg,.jpeg,.png,.webp,.gif'
  if (query.type === 'video') return '.mp4,.mkv,.mov,.avi,.webm'
  return '.jpg,.jpeg,.png,.webp,.gif,.mp4,.mkv,.mov,.avi,.webm'
})

async function load() {
  loading.value = true
  try {
    const params: { type?: 'image' | 'video'; page: number; size: number } = { page: query.page, size: query.size }
    if (query.type) params.type = query.type
    const res = await listMedia(params)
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
  query.page = 1
  load()
}

function triggerUpload() {
  fileInputRef.value?.click()
}

async function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  // 必须在 target.value = '' 之前将 FileList 转为真正的数组
  // 因为 input.files 是 [SameObject] 的实时集合，设置 value='' 会清空它
  const files = Array.from(target.files || [])
  if (files.length === 0) return
  target.value = ''

  const IMAGE_MAX = 10 * 1024 * 1024 // 10MB
  const VIDEO_MAX = 500 * 1024 * 1024 // 500MB
  const imageExt = ['jpg', 'jpeg', 'png', 'webp', 'gif']
  const videoExt = ['mp4', 'mkv', 'mov', 'avi', 'webm']

  uploading.value = true
  try {
    let uploaded = 0
    for (const file of files) {
      const ext = file.name.split('.').pop()?.toLowerCase() || ''
      const isImage = file.type.startsWith('image/') || imageExt.includes(ext)
      const isVideo = file.type.startsWith('video/') || videoExt.includes(ext)
      if (!isImage && !isVideo) {
        ElMessage.error(`文件 ${file.name} 不是支持的图片/视频`)
        continue
      }
      const limit = isImage ? IMAGE_MAX : VIDEO_MAX
      if (file.size > limit) {
        ElMessage.error(`文件 ${file.name} 超过大小上限(${isImage ? '10MB' : '500MB'})`)
        continue
      }
      const fn = isImage ? uploadCover : uploadVideo
      await fn(file)
      uploaded++
    }
    if (uploaded > 0) {
      ElMessage.success(`上传完成,共 ${uploaded} 个文件`)
      query.page = 1
      load()
    }
  } catch (e) {
    // 响应拦截器已弹出错误提示，此处仅兜底
    if (e instanceof Error && e.message) {
      console.error('上传失败:', e.message)
    }
  } finally {
    uploading.value = false
  }
}

async function copyUrl(item: Media) {
  try {
    await navigator.clipboard.writeText(item.url)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.error('复制失败,请手动复制')
  }
}

async function handleDelete(item: Media) {
  try {
    await ElMessageBox.confirm(
      `确定删除文件「${item.original_name || item.filename}」?`,
      '危险操作',
      { type: 'error', confirmButtonText: '删除', confirmButtonClass: 'el-button--danger' },
    )
    await deleteMedia(item.id)
    ElMessage.success('删除成功')
    if (list.value.length === 1 && query.page > 1) query.page--
    load()
  } catch (e) {
    if (e !== 'cancel') {
      // 响应拦截器已弹出错误提示
      console.error('删除失败:', e)
    }
  }
}

// ========== 发布为短剧 ==========
const publishVisible = ref(false)
const publishLoading = ref(false)
const categories = ref<Category[]>([])
// 默认封面：不上传时自动使用
const DEFAULT_COVER = 'https://picsum.photos/seed/duanju-default/400/600'

const publishForm = reactive({
  videoUrl: '',
  videoName: '',
  title: '',
  cover_url: '',
  category_id: undefined as number | undefined,
  description: '',
  tags: '',
  is_free: 1 as 0 | 1,
  price: '0.00',
  duration: 0,
})

async function loadCategories() {
  try {
    categories.value = (await listCategories()) || []
  } catch {
    // ignore
  }
}

function openPublish(item: Media) {
  // 用文件名（去扩展名）作为默认标题
  const baseName = (item.original_name || item.filename || '').replace(/\.[^.]+$/, '')
  publishForm.videoUrl = item.url
  publishForm.videoName = item.original_name || item.filename
  publishForm.title = baseName || '未命名短剧'
  publishForm.cover_url = ''
  publishForm.category_id = undefined
  publishForm.description = ''
  publishForm.tags = ''
  publishForm.is_free = 1
  publishForm.price = '0.00'
  publishForm.duration = 0
  publishVisible.value = true
}

async function submitPublish() {
  if (!publishForm.title.trim()) {
    ElMessage.error('请输入短剧标题')
    return
  }
  if (!publishForm.videoUrl) {
    ElMessage.error('视频地址缺失')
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
      total_episodes: 1,
      is_free: publishForm.is_free,
      price: publishForm.is_free === 1 ? '0' : publishForm.price,
      episodes: [{
        episode_no: 1,
        title: '第1集',
        video_url: publishForm.videoUrl,
        duration: publishForm.duration || 0,
        is_free: publishForm.is_free,
      }],
    }
    const drama = await publishDrama(body)
    ElMessage.success(`发布成功！短剧ID: ${drama.id}，已生成第1集`)
    publishVisible.value = false
    // 跳转到短剧管理页面
    router.push('/dramas')
  } catch {
    // 响应拦截器已提示错误
  } finally {
    publishLoading.value = false
  }
}

onMounted(() => {
  load()
  loadCategories()
})
</script>

<template>
  <div v-loading="loading" class="page-container">
    <div class="page-header">
      <h2>媒体库</h2>
      <p>管理上传的图片和视频文件</p>
    </div>

    <div class="page-card">
      <div class="toolbar">
        <ElSelect
          v-model="query.type"
          placeholder="全部类型"
          clearable
          style="width: 140px"
          @change="onSearch"
        >
          <ElOption label="全部" value="" />
          <ElOption label="图片" value="image" />
          <ElOption label="视频" value="video" />
        </ElSelect>
        <ElButton :icon="Search" type="primary" @click="onSearch">筛选</ElButton>
        <ElButton :icon="Refresh" @click="onReset">重置</ElButton>
        <div class="toolbar-spacer" />
        <input
          ref="fileInputRef"
          type="file"
          :accept="acceptType"
          multiple
          class="upload-hidden"
          @change="handleFileChange"
        />
        <ElButton type="primary" :icon="UploadFilled" :loading="uploading" @click="triggerUpload">
          上传文件
        </ElButton>
      </div>

      <div v-if="list.length === 0" class="empty-state">
        <ElIcon :size="48" color="#cbd5e1"><UploadFilled /></ElIcon>
        <p>暂无媒体文件,点击右上角上传</p>
      </div>

      <div v-else class="media-grid">
        <div v-for="item in list" :key="item.id" class="media-card">
          <div class="media-preview">
            <img v-if="item.type === 'image'" :src="item.url" :alt="item.original_name" />
            <video v-else :src="item.url" controls preload="metadata" />
            <div class="media-type-badge" :class="`type-${item.type}`">
              {{ item.type === 'image' ? '图片' : '视频' }}
            </div>
          </div>
          <div class="media-info">
            <div class="media-name" :title="item.original_name || item.filename">
              {{ item.original_name || item.filename }}
            </div>
            <div class="media-meta">
              <span class="num">{{ formatFileSize(item.size) }}</span>
              <span>{{ formatTime(item.created_at, 'MM-DD HH:mm') }}</span>
            </div>
            <div class="media-actions">
              <ElButton
                v-if="item.type === 'video'"
                text
                size="small"
                type="success"
                :icon="VideoCamera"
                @click="openPublish(item)"
              >发布为短剧</ElButton>
              <ElButton text size="small" :icon="CopyDocument" @click="copyUrl(item)">复制</ElButton>
              <ElButton text size="small" type="danger" :icon="Delete" @click="handleDelete(item)">删除</ElButton>
            </div>
          </div>
        </div>
      </div>

      <div v-if="total > query.size" class="pagination">
        <ElPagination
          v-model:current-page="query.page"
          v-model:page-size="query.size"
          :total="total"
          :page-sizes="[12, 24, 48, 96]"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @current-change="load"
          @size-change="load"
        />
      </div>
    </div>

    <!-- 发布为短剧弹窗 -->
    <ElDialog
      v-model="publishVisible"
      title="发布为短剧"
      width="520px"
      destroy-on-close
    >
      <ElForm label-width="90px" label-position="right">
        <ElFormItem label="视频">
          <div class="publish-video-info">
            <video :src="publishForm.videoUrl" controls preload="metadata" class="publish-video-preview" />
            <div class="publish-video-name">{{ publishForm.videoName }}</div>
          </div>
        </ElFormItem>
        <ElFormItem label="标题" required>
          <ElInput v-model="publishForm.title" placeholder="请输入短剧标题" />
        </ElFormItem>
        <ElFormItem label="封面">
          <UploadButton v-model="publishForm.cover_url" type="image" button-text="上传封面" />
          <div class="cover-tip">不上传将自动使用默认封面</div>
        </ElFormItem>
        <ElFormItem label="分类">
          <ElSelect v-model="publishForm.category_id" placeholder="选择分类" clearable style="width: 100%">
            <ElOption v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="描述">
          <ElInput v-model="publishForm.description" type="textarea" :rows="2" placeholder="短剧简介（选填）" />
        </ElFormItem>
        <ElFormItem label="标签">
          <ElInput v-model="publishForm.tags" placeholder="多个标签用逗号分隔（选填）" />
        </ElFormItem>
        <ElFormItem label="时长(秒)">
          <ElInputNumber v-model="publishForm.duration" :min="0" :max="86400" placeholder="视频时长" />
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
      </ElForm>
      <template #footer>
        <ElButton @click="publishVisible = false">取消</ElButton>
        <ElButton type="primary" :loading="publishLoading" @click="submitPublish">立即发布</ElButton>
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

.upload-hidden {
  display: none;
}

.empty-state {
  padding: 80px 20px;
  text-align: center;
  color: var(--text-secondary);
  p {
    margin: 16px 0 0 0;
    font-size: 13px;
  }
}

.media-card {
  background: var(--card-bg-solid);
  border-radius: var(--radius-card);
  overflow: hidden;
  box-shadow: var(--shadow-sm);
  transition: all 0.2s;
  border: 1px solid var(--border-color-light);

  &:hover {
    transform: translateY(-2px);
    box-shadow: var(--shadow-md);
    border-color: rgba(0, 0, 0, 0.15);

    .media-type-badge {
      opacity: 1;
    }
  }
}

.media-preview {
  position: relative;
  width: 100%;
  aspect-ratio: 4 / 3;
  background: #f5f7fa;
  overflow: hidden;

  img,
  video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
  video {
    background: #000;
  }
}

.media-type-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 11px;
  color: #fff;
  opacity: 0.9;
  transition: opacity 0.2s;
  backdrop-filter: blur(4px);

  &.type-image {
    background: rgba(10, 10, 10, 0.85);
  }
  &.type-video {
    background: rgba(64, 64, 64, 0.85);
  }
}

.media-info {
  padding: 12px;
}

.media-name {
  font-size: 13px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-bottom: 6px;
}

.media-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.media-actions {
  display: flex;
  justify-content: space-between;
  border-top: 1px solid var(--border-color-light);
  padding-top: 8px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.publish-video-info {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.publish-video-preview {
  width: 200px;
  max-width: 100%;
  border-radius: 6px;
}
.publish-video-name {
  font-size: 12px;
  color: var(--text-secondary);
  word-break: break-all;
}
.cover-tip {
  font-size: 11px;
  color: var(--text-secondary);
  margin-top: 6px;
}
</style>
