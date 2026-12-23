import type { Audiobook, Book, ExternalAudiobookResult, ExternalBookResult } from '../types'
import type { ApiClient } from './client'

export interface CreateBookPayload {
  isbn?: string
  title?: string
  author?: string
  total_pages?: number
  cover_url?: string
}

export interface CreateAudiobookPayload {
  asin?: string
  title: string
  author?: string
  narrator?: string
  total_length: string
  cover_url?: string
}

export function createCatalogApi(client: ApiClient) {
  return {
    searchLocalBooks: (q: string) =>
      client.get<Book[]>(`/books/search?q=${encodeURIComponent(q)}`),
    searchExternalBooks: (q: string) =>
      client.get<ExternalBookResult[]>(`/books/search/external?q=${encodeURIComponent(q)}`),
    createBook: (payload: CreateBookPayload) => client.post<Book>('/books', payload),
    updateBook: (id: number, payload: CreateBookPayload) => client.put<Book>(`/books/${id}`, payload),
    searchLocalAudiobooks: (q: string) =>
      client.get<Audiobook[]>(`/audiobooks/search?q=${encodeURIComponent(q)}`),
    searchExternalAudiobooks: (q: string) =>
      client.get<ExternalAudiobookResult[]>(`/audiobooks/search/external?q=${encodeURIComponent(q)}`),
    createAudiobook: (payload: CreateAudiobookPayload) =>
      client.post<Audiobook>('/audiobooks', payload),
  }
}
