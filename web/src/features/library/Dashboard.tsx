import { useCallback, useRef, useState } from 'react'
import { ToastStack, type ToastItem } from '../../components/Toast'
import { useMetadataEvents } from '../../hooks/useMetadataEvents'
import { useProgress } from '../../hooks/useProgress'
import type { Audiobook, Book, EnrichedProgress } from '../../types'
import { useAuth } from '../auth/AuthContext'
import { AddAudiobookModal } from './AddAudiobookModal'
import { AddBookModal } from './AddBookModal'
import { EditBookModal } from './EditBookModal'
import { ProgressCard } from './ProgressCard'

export function Dashboard() {
  const { user, token, apiUrl, client, onLogout } = useAuth()
  const {
    items,
    loading,
    error,
    applyBookUpdate,
    applyAudiobookUpdate,
    updatePage,
    updateTime,
    linkBook,
    linkAudiobook,
    createProgress,
    removeProgress,
  } = useProgress(client)

  const [showBookModal, setShowBookModal] = useState(false)
  const [showAudiobookModal, setShowAudiobookModal] = useState(false)
  const [linkingTarget, setLinkingTarget] = useState<EnrichedProgress | null>(null)
  const [editingBook, setEditingBook] = useState<Book | null>(null)
  const [toasts, setToasts] = useState<ToastItem[]>([])
  const toastIdRef = useRef(1)

  const notify = useCallback((message: string, tone: 'info' | 'success' | 'error' = 'info') => {
    const id = toastIdRef.current++
    setToasts((prev) => [...prev, { id, message, tone }])
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 4000)
  }, [])

  const dismissToast = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  useMetadataEvents({
    apiUrl,
    token,
    onUnauthorized: onLogout,
    onBookMetadataFetched: (updatedBook) => {
      applyBookUpdate(updatedBook)
      if (updatedBook.metadata_status === 'ready' && updatedBook.title) {
        notify(`Loaded metadata for "${updatedBook.title}"`, 'success')
      } else if (updatedBook.metadata_status === 'failed') {
        notify(`Couldn't auto-fill ISBN ${updatedBook.isbn} — click Edit details`, 'error')
      }
    },
    onAudiobookMetadataFetched: (updatedAudiobook) => {
      applyAudiobookUpdate(updatedAudiobook)
      const count = updatedAudiobook.chapters?.length ?? 0
      if (count > 0) {
        notify(`Loaded ${count} chapters for "${updatedAudiobook.title}"`, 'success')
      }
    },
  })

  const handleBookSelected = async (book: Book, linkingId: number | null) => {
    if (linkingId) {
      await linkBook(linkingId, book.id)
      notify(`Linked "${book.title || book.isbn}" for cross-format sync`, 'success')
    } else {
      await createProgress({ book_id: book.id })
      notify(
        book.metadata_status === 'pending'
          ? `Tracking ISBN ${book.isbn} — fetching details live...`
          : `Added "${book.title}" to your shelf`,
        'success'
      )
    }
    setShowBookModal(false)
    setLinkingTarget(null)
  }

  const handleAudiobookSelected = async (audiobook: Audiobook, linkingId: number | null) => {
    if (linkingId) {
      await linkAudiobook(linkingId, audiobook.id)
      notify(`Linked "${audiobook.title}" for cross-format sync`, 'success')
    } else {
      await createProgress({ audiobook_id: audiobook.id })
      notify(`Added "${audiobook.title}" to your shelf`, 'success')
    }
    setShowAudiobookModal(false)
    setLinkingTarget(null)
  }

  const syncedCount = items.filter((i) => i.book && i.audiobook).length

  return (
    <>
      <header className="header">
        <div>
          <h1>Book Boy</h1>
          <p className="subtitle">
            Welcome, {user.username}
            {items.length > 0 && ` · ${items.length} tracked (${syncedCount} cross-format synced)`}
          </p>
        </div>
        <div className="button-group">
          <button
            type="button"
            onClick={() => {
              setLinkingTarget(null)
              setShowBookModal(true)
            }}
            className="btn btn-primary"
          >
            + Book
          </button>
          <button
            type="button"
            onClick={() => {
              setLinkingTarget(null)
              setShowAudiobookModal(true)
            }}
            className="btn btn-secondary"
          >
            + Audiobook
          </button>
          <button type="button" onClick={onLogout} className="btn btn-ghost">
            Logout
          </button>
        </div>
      </header>

      <main>
        {error && <div className="error">{error}</div>}

        {loading ? (
          <div className="grid">
            <div className="book-card"><div className="skeleton skeleton-card" /></div>
            <div className="book-card"><div className="skeleton skeleton-card" /></div>
          </div>
        ) : items.length === 0 ? (
          <div className="card empty-state">
            <h2>Your shelf is empty</h2>
            <p>Search for a book or add an audiobook to start syncing pages and timestamps.</p>
            <div className="empty-actions">
              <button type="button" className="btn btn-primary" onClick={() => setShowBookModal(true)}>
                + Add Your First Book
              </button>
            </div>
          </div>
        ) : (
          <div className="grid">
            {items.map((item) => (
              <ProgressCard
                key={item.id}
                item={item}
                onUpdatePage={async (id, page) => {
                  await updatePage(id, page)
                }}
                onUpdateTime={async (id, time) => {
                  await updateTime(id, time)
                }}
                onLinkBook={(prog) => {
                  setLinkingTarget(prog)
                  setShowBookModal(true)
                }}
                onLinkAudiobook={(prog) => {
                  setLinkingTarget(prog)
                  setShowAudiobookModal(true)
                }}
                onEditBook={(b) => setEditingBook(b)}
                onDelete={removeProgress}
                onNotify={notify}
              />
            ))}
          </div>
        )}
      </main>

      {showBookModal && (
        <AddBookModal
          linkingToProgressId={linkingTarget?.id ?? null}
          prefillTitle={linkingTarget?.audiobook?.title ?? null}
          onClose={() => {
            setShowBookModal(false)
            setLinkingTarget(null)
          }}
          onBookSelected={handleBookSelected}
        />
      )}

      {showAudiobookModal && (
        <AddAudiobookModal
          linkingToProgressId={linkingTarget?.id ?? null}
          prefillTitle={linkingTarget?.book?.title ?? null}
          onClose={() => {
            setShowAudiobookModal(false)
            setLinkingTarget(null)
          }}
          onAudiobookSelected={handleAudiobookSelected}
        />
      )}

      {editingBook && (
        <EditBookModal
          book={editingBook}
          onClose={() => setEditingBook(null)}
          onSaved={(updated) => {
            applyBookUpdate(updated)
            setEditingBook(null)
            notify(`Updated "${updated.title}"`, 'success')
          }}
        />
      )}

      <ToastStack toasts={toasts} onDismiss={dismissToast} />
    </>
  )
}
