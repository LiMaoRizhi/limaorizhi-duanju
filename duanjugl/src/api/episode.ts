import request from './request'
import type { Episode, EpisodeCreateDTO, EpisodeUpdateDTO } from '@/types'

export function listEpisodes(dramaId: number) {
  return request.get<unknown, Episode[]>(`/admin/episodes/${dramaId}`)
}

export function createEpisode(body: EpisodeCreateDTO) {
  return request.post('/admin/episodes', body)
}

export function updateEpisode(id: number, body: EpisodeUpdateDTO) {
  return request.put(`/admin/episodes/${id}`, body)
}

export function deleteEpisode(id: number) {
  return request.delete(`/admin/episodes/${id}`)
}
