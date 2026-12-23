export type MetadataStatus = 'pending' | 'ready' | 'failed'

export interface User {
  id: number
  username: string
  email: string
}

export interface Book {
  id: number
  isbn?: string
  title: string
  author?: string
  total_pages: number
  cover_url?: string
  metadata_status: MetadataStatus
}

export interface AudiobookChapter {
  title: string
  start_sec: number
  length_sec: number
}

export interface Audiobook {
  id: number
  asin?: string
  title: string
  author?: string
  narrator?: string
  total_length: string
  cover_url?: string
  chapters?: AudiobookChapter[]
  metadata_status?: MetadataStatus
}

export interface EnrichedProgress {
  id: number
  user_id: number
  book_id?: number | null
  audiobook_id?: number | null
  book_page?: number | null
  audiobook_time?: string | null
  completion_percent: number
  created_at: string
  updated_at: string
  book?: Book | null
  audiobook?: Audiobook | null
}

export interface ExternalBookResult {
  title: string
  author?: string
  isbn?: string
  total_pages: number
  cover_url?: string
}

export interface ExternalAudiobookResult {
  asin?: string
  title: string
  author?: string
  narrator?: string
  total_length: string
  runtime_length_min: number
  cover_url?: string
}

export interface AuthResponse {
  token: string
  user: User
}
