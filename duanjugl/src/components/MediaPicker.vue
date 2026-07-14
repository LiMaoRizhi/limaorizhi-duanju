<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { listMedia } from '@/api/media'
import { formatFileSize } from '@/utils/format'
import type { Media } from '@/types'

const props = defineProps<{
  modelValue: boolean
  type: 'image' | 'video'
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', val: boolean): void
  (e: 'select', url: string): void
}>()

const loading = ref(false)
const list = ref<Media[]>([])
const total = ref(0)
const page = ref(1)
const size = ref(24)
const selectedUrl = ref('')

async function load() {
  loading.value = true
  try {
    const res = await listMedia({ type: props.type, page: page.value, size: size.value })
    list.value = res.list || []
    total.value = res.total
  } catch (e) {
    // 不再静默吞掉错误，提示用户避免误以为媒体库为空
    ElMessage.error(`加载${props.type === 'image' ? '图片' : '视频'}列表失败`)
    list.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

watch(
  () => props.modelValue,
  (val) => {
    if (val) {
      selectedUrl.value = ''
      page.value = 1
      load()
    }
  },
)

function selectItem(item: Media) {
  selectedUrl.value = item.url
}

function confirm() {
  if (!selectedUrl.value) {
    ElMessage.warning('请先选择一个文件')
    return
  }
  emit('select', selectedUrl.value)
  emit('update:modelValue', false)
}

function close() {
  emit('update:modelValue', false)
}
</script>

<template>
  <ElDialog
    :model-value="modelValue"
    title="从媒体库选择"
    width="840px"
    @update:model-value="close"
  >
    <div v-loading="loading" class="picker-body">
      <div v-if="list.length === 0 && !loading" class="empty">
        <p>媒体库中没有{{ type === 'image' ? '图片' : '视频' }}，请先上传</p>
      </div>
      <div v-else class="picker-grid">
        <div
          v-for="item in list"
          :key="item.id"
          class="picker-item"
          :class="{ selected: selectedUrl === item.url }"
          @click="selectItem(item)"
        >
          <div class="picker-preview">
            <img v-if="item.type === 'image'" :src="item.url" :alt="item.original_name" />
            <video v-else :src="item.url" preload="metadata" />
          </div>
          <div class="picker-name">{{ item.original_name || item.filename }}</div>
          <div class="picker-size">{{ formatFileSize(item.size) }}</div>
        </div>
      </div>
      <div v-if="total > size" class="picker-pagination">
        <ElPagination
          v-model:current-page="page"
          :page-size="size"
          :total="total"
          layout="prev, pager, next"
          background
          @current-change="load"
        />
      </div>
    </div>
    <template #footer>
      <ElButton @click="close">取消</ElButton>
      <ElButton type="primary" :disabled="!selectedUrl" @click="confirm">确定选择</ElButton>
    </template>
  </ElDialog>
</template>

<style scoped lang="scss">
.picker-body {
  min-height: 300px;
  max-height: 500px;
  overflow-y: auto;
}

.empty {
  text-align: center;
  padding: 80px 20px;
  color: var(--text-secondary);
  font-size: 14px;
}

.picker-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}

.picker-item {
  border: 2px solid transparent;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.15s;
  background: #f5f7fa;

  &:hover {
    border-color: rgba(59, 130, 246, 0.4);
  }
  &.selected {
    border-color: #2563eb;
    box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.2);
  }
}

.picker-preview {
  width: 100%;
  aspect-ratio: 4 / 3;
  overflow: hidden;
  background: #000;

  img,
  video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}

.picker-name {
  padding: 6px 8px 2px;
  font-size: 11px;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-size {
  padding: 0 8px 6px;
  font-size: 10px;
  color: var(--text-secondary);
}

.picker-pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}
</style>
