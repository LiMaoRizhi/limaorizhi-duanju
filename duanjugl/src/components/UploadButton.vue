<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { UploadFilled, FolderOpened } from '@element-plus/icons-vue'
import { uploadCover, uploadVideo } from '@/api/media'
import MediaPicker from './MediaPicker.vue'
import type { UploadResult } from '@/types'

const props = withDefaults(
  defineProps<{
    type: 'image' | 'video'
    modelValue?: string
    buttonText?: string
    accept?: string
    maxSize?: number // MB
  }>(),
  {
    buttonText: '上传文件',
    accept: '',
    maxSize: 0,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', url: string): void
  (e: 'uploaded', result: UploadResult): void
}>()

const loading = ref(false)
const inputRef = ref<HTMLInputElement>()
const showPicker = ref(false)

const defaultAccept =
  props.accept ||
  (props.type === 'image' ? '.jpg,.jpeg,.png,.webp,.gif' : '.mp4,.mkv,.mov,.avi,.webm')
const defaultMaxSize = props.maxSize || (props.type === 'image' ? 10 : 500)

function trigger() {
  inputRef.value?.click()
}

async function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  target.value = '' // 允许重复选择同一文件

  if (file.size > defaultMaxSize * 1024 * 1024) {
    ElMessage.error(`文件不能超过 ${defaultMaxSize}MB`)
    return
  }

  loading.value = true
  try {
    const fn = props.type === 'image' ? uploadCover : uploadVideo
    const result = await fn(file)
    emit('update:modelValue', result.url)
    emit('uploaded', result)
    ElMessage.success('上传成功')
  } catch {
    // 错误已在拦截器提示
  } finally {
    loading.value = false
  }
}

function onPickerSelect(url: string) {
  emit('update:modelValue', url)
  ElMessage.success('已从媒体库选择')
}
</script>

<template>
  <div class="upload-button">
    <input
      ref="inputRef"
      type="file"
      :accept="defaultAccept"
      class="upload-hidden"
      @change="handleFileChange"
    />
    <div class="btn-group">
      <ElButton :loading="loading" :icon="UploadFilled" @click="trigger">
        {{ buttonText }}
      </ElButton>
      <ElButton :icon="FolderOpened" @click="showPicker = true">从媒体库选</ElButton>
    </div>
    <MediaPicker v-model="showPicker" :type="type" @select="onPickerSelect" />
    <div v-if="modelValue" class="preview">
      <template v-if="type === 'image'">
        <img :src="modelValue" class="preview-img" />
      </template>
      <template v-else>
        <video :src="modelValue" class="preview-video" controls />
      </template>
      <div class="preview-url">{{ modelValue }}</div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.upload-hidden {
  display: none;
}

.btn-group {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.preview {
  margin-top: 12px;

  .preview-img {
    width: 120px;
    height: 160px;
    object-fit: cover;
    border-radius: 6px;
    border: 1px solid var(--border-color);
  }
  .preview-video {
    width: 100%;
    max-width: 320px;
    border-radius: 6px;
  }
  .preview-url {
    margin-top: 6px;
    font-size: 11px;
    color: var(--text-secondary);
    word-break: break-all;
  }
}
</style>
