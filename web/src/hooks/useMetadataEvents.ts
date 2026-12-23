import { useEffect, useRef } from 'react'
import { fetchEventSource } from '@microsoft/fetch-event-source'
import type { Audiobook, Book } from '../types'

class FatalAuthError extends Error {}

interface UseMetadataEventsOptions {
  apiUrl: string
  token: string
  onBookMetadataFetched: (book: Book) => void
  onAudiobookMetadataFetched: (audiobook: Audiobook) => void
  onUnauthorized: () => void
}

/**
 * Subscribes to /events SSE stream for both book and audiobook metadata updates.
 * Only logs the user out on HTTP 401/403; transient disconnects auto-reconnect cleanly.
 */
export function useMetadataEvents({
  apiUrl,
  token,
  onBookMetadataFetched,
  onAudiobookMetadataFetched,
  onUnauthorized,
}: UseMetadataEventsOptions) {
  const onBookRef = useRef(onBookMetadataFetched)
  const onAudioRef = useRef(onAudiobookMetadataFetched)
  const onUnauthorizedRef = useRef(onUnauthorized)

  onBookRef.current = onBookMetadataFetched
  onAudioRef.current = onAudiobookMetadataFetched
  onUnauthorizedRef.current = onUnauthorized

  useEffect(() => {
    const controller = new AbortController()

    fetchEventSource(`${apiUrl}/events?token=${encodeURIComponent(token)}`, {
      signal: controller.signal,
      async onopen(response) {
        if (response.status === 401 || response.status === 403) {
          onUnauthorizedRef.current()
          throw new FatalAuthError('Unauthorized SSE stream')
        }
        if (!response.ok) {
          throw new Error(`SSE connection failed: ${response.status}`)
        }
      },
      onmessage(event) {
        if (!event.data) return
        try {
          if (event.event === 'book.metadata_fetched') {
            onBookRef.current(JSON.parse(event.data) as Book)
          } else if (event.event === 'audiobook.metadata_fetched') {
            onAudioRef.current(JSON.parse(event.data) as Audiobook)
          }
        } catch {
          // Ignore malformed SSE frames
        }
      },
      onerror(err) {
        if (err instanceof FatalAuthError) {
          throw err
        }
        return 3000
      },
    }).catch(() => {
      // Aborted on unmount or fatal auth error already handled
    })

    return () => {
      controller.abort()
    }
  }, [apiUrl, token])
}
