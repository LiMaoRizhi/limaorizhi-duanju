import request from './request'
import type { PageData, Media, UploadResult } from '@/types'

export function uploadCover(file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post<unknown, UploadResult>('/admin/upload/cover', form)
}

export function uploadVideo(file: File) {
  const form = new FormData()
  form.append('file', file)
  return request.post<unknown, UploadResult>('/admin/upload/video', form, {
    timeout: 120000,
  })
}

export function listMedia(params: { type?: 'image' | 'video'; page: number; size: number }) {
  return request.get<unknown, PageData<Media>>('/admin/media', { params })
}

export function deleteMedia(id: number) {
  return request.delete(`/admin/media/${id}`)
}
