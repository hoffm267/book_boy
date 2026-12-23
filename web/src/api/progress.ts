import type { EnrichedProgress } from '../types'
import type { ApiClient } from './client'

export interface CreateProgressPayload {
  book_id?: number
  audiobook_id?: number
  book_page?: number
  audiobook_time?: string
}

export function createProgressApi(client: ApiClient) {
  return {
    list: () => client.get<EnrichedProgress[]>('/progress'),
    create: (payload: CreateProgressPayload) =>
      client.post<EnrichedProgress>('/progress', payload),
    updatePage: (id: number, page: number) =>
      client.patch<EnrichedProgress>(`/progress/${id}/page`, { page }),
    updateTime: (id: number, audiobook_time: string) =>
      client.patch<EnrichedProgress>(`/progress/${id}/time`, { audiobook_time }),
    linkBook: (id: number, book_id: number) =>
      client.patch<EnrichedProgress>(`/progress/${id}/book`, { book_id }),
    linkAudiobook: (id: number, audiobook_id: number) =>
      client.patch<EnrichedProgress>(`/progress/${id}/audiobook`, { audiobook_id }),
    remove: (id: number) => client.delete(`/progress/${id}`),
  }
}
