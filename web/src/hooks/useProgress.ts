import { useCallback, useEffect, useMemo, useState } from 'react'
import { createProgressApi } from '../api/progress'
import type { ApiClient } from '../api/client'
import type { Audiobook, Book, EnrichedProgress } from '../types'

export function useProgress(client: ApiClient) {
  const api = useMemo(() => createProgressApi(client), [client])
  const [items, setItems] = useState<EnrichedProgress[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const refresh = useCallback(async () => {
    try {
      setError(null)
      const data = await api.list()
      setItems(Array.isArray(data) ? data : [])
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load reading progress')
    } finally {
      setLoading(false)
    }
  }, [api])

  useEffect(() => {
    refresh()
  }, [refresh])

  const upsertItem = useCallback((updated: EnrichedProgress) => {
    setItems((prev) => {
      const exists = prev.some((item) => item.id === updated.id)
      if (!exists) return [updated, ...prev]
      return prev.map((item) => (item.id === updated.id ? updated : item))
    })
  }, [])

  const applyBookUpdate = useCallback((updatedBook: Book) => {
    setItems((prev) =>
      prev.map((item) =>
        item.book && item.book.id === updatedBook.id
          ? { ...item, book: updatedBook }
          : item
      )
    )
  }, [])

  const applyAudiobookUpdate = useCallback((updatedAudiobook: Audiobook) => {
    setItems((prev) =>
      prev.map((item) =>
        item.audiobook && item.audiobook.id === updatedAudiobook.id
          ? { ...item, audiobook: updatedAudiobook }
          : item
      )
    )
  }, [])

  const updatePage = useCallback(
    async (id: number, page: number) => {
      const updated = await api.updatePage(id, page)
      upsertItem(updated)
      return updated
    },
    [api, upsertItem]
  )

  const updateTime = useCallback(
    async (id: number, timeHMS: string) => {
      const updated = await api.updateTime(id, timeHMS)
      upsertItem(updated)
      return updated
    },
    [api, upsertItem]
  )

  const linkBook = useCallback(
    async (progressId: number, bookId: number) => {
      const updated = await api.linkBook(progressId, bookId)
      upsertItem(updated)
      return updated
    },
    [api, upsertItem]
  )

  const linkAudiobook = useCallback(
    async (progressId: number, audiobookId: number) => {
      const updated = await api.linkAudiobook(progressId, audiobookId)
      upsertItem(updated)
      return updated
    },
    [api, upsertItem]
  )

  const createProgress = useCallback(
    async (payload: { book_id?: number; audiobook_id?: number }) => {
      const created = await api.create(payload)
      upsertItem(created)
      return created
    },
    [api, upsertItem]
  )

  const removeProgress = useCallback(
    async (id: number) => {
      await api.remove(id)
      setItems((prev) => prev.filter((item) => item.id !== id))
    },
    [api]
  )

  return {
    items,
    loading,
    error,
    refresh,
    applyBookUpdate,
    applyAudiobookUpdate,
    updatePage,
    updateTime,
    linkBook,
    linkAudiobook,
    createProgress,
    removeProgress,
  }
}
