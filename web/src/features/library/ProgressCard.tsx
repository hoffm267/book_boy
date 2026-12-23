import { useEffect, useState } from 'react'
import { DurationInput } from '../../components/DurationInput'
import { ProgressBar } from '../../components/ProgressBar'
import type { Book, EnrichedProgress } from '../../types'
import {
  findChapterAtTime,
  formatSecondsToHMS,
  pageToTimestamp,
  parseHMSToSeconds,
  timestampToPage,
} from '../../utils/conversion'

interface ProgressCardProps {
  item: EnrichedProgress
  onUpdatePage: (progressId: number, page: number) => Promise<void>
  onUpdateTime: (progressId: number, timeHMS: string) => Promise<void>
  onLinkBook: (progress: EnrichedProgress) => void
  onLinkAudiobook: (progress: EnrichedProgress) => void
  onEditBook: (book: Book) => void
  onDelete: (progressId: number) => Promise<void>
  onNotify: (message: string, tone?: 'info' | 'success' | 'error') => void
}

export function ProgressCard({
  item,
  onUpdatePage,
  onUpdateTime,
  onLinkBook,
  onLinkAudiobook,
  onEditBook,
  onDelete,
  onNotify,
}: ProgressCardProps) {
  const { book, audiobook } = item
  const isSynced = Boolean(book && audiobook)
  const isPending = book?.metadata_status === 'pending'
  const isFailed = book?.metadata_status === 'failed'

  const [imgError, setImgError] = useState(false)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [activeMode, setActiveMode] = useState<'page' | 'time'>(book ? 'page' : 'time')
  const [draftPage, setDraftPage] = useState<string>(String(item.book_page ?? 1))
  const [draftTime, setDraftTime] = useState<string>(item.audiobook_time || '00:00:00')
  const [saving, setSaving] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)

  useEffect(() => {
    setDraftPage(String(item.book_page ?? 1))
  }, [item.book_page])

  useEffect(() => {
    setDraftTime(item.audiobook_time || '00:00:00')
  }, [item.audiobook_time])

  const coverUrl = book?.cover_url || audiobook?.cover_url
  const displayAuthor = book?.author || audiobook?.author

  useEffect(() => {
    setImgError(false)
  }, [coverUrl])

  useEffect(() => {
    if (!book && audiobook) setActiveMode('time')
    if (book && !audiobook) setActiveMode('page')
  }, [book, audiobook])

  const displayTitle = book?.title || audiobook?.title || (book?.isbn ? `ISBN ${book.isbn}` : 'Untitled')
  const totalPages = book?.total_pages ?? 0
  const totalAudioSecs = parseHMSToSeconds(audiobook?.total_length)

  // Live conversion preview as the user types or nudges
  const parsedPage = parseInt(draftPage, 10)
  const previewTimestamp =
    isSynced && activeMode === 'page' && !Number.isNaN(parsedPage) && totalPages > 0 && audiobook
      ? pageToTimestamp(parsedPage, totalPages, audiobook.total_length)
      : null

  const previewPage =
    isSynced && activeMode === 'time' && totalPages > 0 && audiobook
      ? timestampToPage(draftTime, totalPages, audiobook.total_length)
      : null

  const currentChapter = findChapterAtTime(audiobook?.chapters, item.audiobook_time)
  const previewChapter = findChapterAtTime(audiobook?.chapters, previewTimestamp)

  const handleSave = async () => {
    setSaving(true)
    try {
      if (activeMode === 'page' && book) {
        const page = parseInt(draftPage, 10)
        if (Number.isNaN(page) || page < 1) {
          onNotify('Enter a valid page number (1 or higher)', 'error')
          return
        }
        await onUpdatePage(item.id, page)
        onNotify(
          previewTimestamp ? `Saved! Switch to audiobook at ${previewTimestamp}` : `Updated to page ${page}`,
          'success'
        )
      } else if (activeMode === 'time' && audiobook) {
        await onUpdateTime(item.id, draftTime)
        onNotify(
          previewPage ? `Saved! Open physical book to page ${previewPage}` : `Updated time to ${draftTime}`,
          'success'
        )
      }
      setDrawerOpen(false)
    } catch (err) {
      onNotify(err instanceof Error ? err.message : 'Failed to save progress', 'error')
    } finally {
      setSaving(false)
    }
  }

  const nudgePage = (delta: number) => {
    const base = Number.isNaN(parsedPage) ? item.book_page ?? 1 : parsedPage
    const next = Math.max(1, totalPages > 0 ? Math.min(totalPages, base + delta) : base + delta)
    setActiveMode('page')
    setDraftPage(String(next))
    setDrawerOpen(true)
  }

  const nudgeMinutes = (deltaMins: number) => {
    const base = parseHMSToSeconds(draftTime)
    let next = Math.max(0, base + deltaMins * 60)
    if (totalAudioSecs > 0) next = Math.min(totalAudioSecs, next)
    setActiveMode('time')
    setDraftTime(formatSecondsToHMS(next))
    setDrawerOpen(true)
  }

  const handleCopy = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      onNotify(`Copied ${text}`, 'info')
    } catch {
      onNotify('Could not copy to clipboard', 'error')
    }
  }

  const handleDelete = async () => {
    setSaving(true)
    try {
      await onDelete(item.id)
      onNotify(`Removed "${displayTitle}"`, 'info')
    } catch (err) {
      onNotify(err instanceof Error ? err.message : 'Failed to delete', 'error')
      setSaving(false)
    }
  }

  return (
    <article className={`book-card ${isPending ? 'book-card-pending' : ''}`}>
      <div className="book-card-top">
        <div className="cover-frame">
          {isPending ? (
            <div className="skeleton cover-skeleton" aria-label="Loading cover" />
          ) : coverUrl && !imgError ? (
            <img
              src={coverUrl}
              alt={displayTitle}
              className="book-cover"
              loading="lazy"
              onError={() => setImgError(true)}
            />
          ) : (
            <div className="cover-fallback" aria-hidden="true">
              <span>{displayTitle.slice(0, 2).toUpperCase()}</span>
            </div>
          )}
        </div>

        <div className="book-meta">
          <div className="badge-row">
            {isSynced ? (
              <span className="badge badge-synced">Cross-Format Synced</span>
            ) : book ? (
              <span className="badge badge-book">Physical Book</span>
            ) : (
              <span className="badge badge-audio">Audiobook</span>
            )}
            {isPending && <span className="badge badge-pending">Fetching metadata...</span>}
          </div>

          {isPending ? (
            <div className="meta-skeleton-stack">
              <div className="skeleton skeleton-title" />
              <div className="skeleton skeleton-author" />
            </div>
          ) : (
            <>
              <h3 className="book-title">{displayTitle}</h3>
              {(displayAuthor || audiobook?.narrator) && (
                <p className="book-author">
                  {[
                    displayAuthor ? `by ${displayAuthor}` : null,
                    audiobook?.narrator ? `Narrated by ${audiobook.narrator}` : null,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              )}
            </>
          )}

          {isFailed && book && (
            <div className="metadata-failed-banner">
              <span>ISBN lookup missed.</span>
              <button type="button" className="link-btn" onClick={() => onEditBook(book)}>
                Edit details
              </button>
            </div>
          )}

          <div className="format-positions">
            {book && (
              <div className="position-pill">
                <span className="position-label">Book</span>
                <strong>
                  p. {item.book_page ?? 1}
                  {totalPages > 0 ? ` / ${totalPages}` : ''}
                </strong>
              </div>
            )}
            {audiobook && (
              <div className="position-pill">
                <span className="position-label">Audio</span>
                <strong>
                  {item.audiobook_time || '00:00:00'} / {audiobook.total_length}
                </strong>
              </div>
            )}
            {currentChapter && (
              <div className="position-pill position-pill-chapter">
                <span className="position-label">{currentChapter.title}</span>
                <strong>+{currentChapter.offsetHMS}</strong>
              </div>
            )}
          </div>
        </div>
      </div>

      <ProgressBar percent={item.completion_percent} />

      {!drawerOpen ? (
        <div className="card-footer">
          <div className="quick-nudges">
            {book && (
              <button type="button" className="chip-btn" onClick={() => nudgePage(10)}>
                +10p
              </button>
            )}
            {audiobook && (
              <button type="button" className="chip-btn" onClick={() => nudgeMinutes(15)}>
                +15m
              </button>
            )}
            {book && !audiobook && (
              <button type="button" className="chip-btn chip-accent" onClick={() => onLinkAudiobook(item)}>
                + Link Audio
              </button>
            )}
            {audiobook && !book && (
              <button type="button" className="chip-btn chip-accent" onClick={() => onLinkBook(item)}>
                + Link Book
              </button>
            )}
          </div>

          <div className="book-actions">
            <button
              type="button"
              onClick={() => setDrawerOpen(true)}
              className="btn btn-primary btn-sm"
            >
              {isSynced ? 'Switch / Update' : 'Update'}
            </button>

            {confirmDelete ? (
              <div className="confirm-delete">
                <button
                  type="button"
                  onClick={handleDelete}
                  disabled={saving}
                  className="btn btn-danger btn-sm"
                >
                  Confirm
                </button>
                <button
                  type="button"
                  onClick={() => setConfirmDelete(false)}
                  className="btn btn-ghost btn-sm"
                >
                  Cancel
                </button>
              </div>
            ) : (
              <button
                type="button"
                onClick={() => setConfirmDelete(true)}
                className="btn btn-ghost btn-sm"
                aria-label={`Remove ${displayTitle}`}
              >
                Remove
              </button>
            )}
          </div>
        </div>
      ) : (
        <div className="sync-drawer">
          {isSynced && (
            <div className="mode-toggle" role="tablist">
              <button
                type="button"
                role="tab"
                aria-selected={activeMode === 'page'}
                className={`mode-btn ${activeMode === 'page' ? 'active' : ''}`}
                onClick={() => setActiveMode('page')}
              >
                Update by Page
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={activeMode === 'time'}
                className={`mode-btn ${activeMode === 'time' ? 'active' : ''}`}
                onClick={() => setActiveMode('time')}
              >
                Update by Audio Time
              </button>
            </div>
          )}

          {activeMode === 'page' && book && (
            <div className="drawer-input-row">
              <label className="drawer-label">
                <span>Current page{totalPages > 0 ? ` (1–${totalPages})` : ''}</span>
                <input
                  type="number"
                  min={1}
                  max={totalPages > 0 ? totalPages : undefined}
                  value={draftPage}
                  onChange={(e) => setDraftPage(e.target.value)}
                />
              </label>
              <div className="nudge-row">
                <button type="button" className="chip-btn" onClick={() => nudgePage(5)}>+5p</button>
                <button type="button" className="chip-btn" onClick={() => nudgePage(10)}>+10p</button>
                <button type="button" className="chip-btn" onClick={() => nudgePage(25)}>+25p</button>
              </div>
            </div>
          )}

          {activeMode === 'time' && audiobook && (
            <div className="drawer-input-row">
              <span className="drawer-label">Current timestamp (max {audiobook.total_length})</span>
              <DurationInput
                value={draftTime}
                onChange={setDraftTime}
                maxSeconds={totalAudioSecs > 0 ? totalAudioSecs : undefined}
              />
              <div className="nudge-row">
                <button type="button" className="chip-btn" onClick={() => nudgeMinutes(15)}>+15m</button>
                <button type="button" className="chip-btn" onClick={() => nudgeMinutes(30)}>+30m</button>
                <button type="button" className="chip-btn" onClick={() => nudgeMinutes(60)}>+1h</button>
              </div>
              {audiobook.chapters && audiobook.chapters.length > 0 && (
                <label className="drawer-label">
                  <span>Or jump to chapter start</span>
                  <select
                    className="chapter-select"
                    value={findChapterAtTime(audiobook.chapters, draftTime)?.index ?? 0}
                    onChange={(e) => {
                      const ch = audiobook.chapters?.[Number(e.target.value)]
                      if (ch) setDraftTime(formatSecondsToHMS(ch.start_sec))
                    }}
                  >
                    {audiobook.chapters.map((ch, idx) => (
                      <option key={`${ch.title}-${idx}`} value={idx}>
                        {ch.title} ({formatSecondsToHMS(ch.start_sec)})
                      </option>
                    ))}
                  </select>
                </label>
              )}
            </div>
          )}

          {previewTimestamp && (
            <div className="live-preview">
              <div>
                <span className="preview-kicker">Switch to audiobook at</span>
                <strong className="preview-value">{previewTimestamp}</strong>
                {previewChapter && (
                  <span className="preview-chapter">
                    {previewChapter.title} · {previewChapter.offsetHMS} in
                  </span>
                )}
              </div>
              <button
                type="button"
                className="chip-btn"
                onClick={() =>
                  handleCopy(
                    previewChapter
                      ? `${previewTimestamp} (${previewChapter.title}, +${previewChapter.offsetHMS})`
                      : previewTimestamp
                  )
                }
              >
                Copy
              </button>
            </div>
          )}

          {previewPage !== null && (
            <div className="live-preview">
              <div>
                <span className="preview-kicker">Open physical book to</span>
                <strong className="preview-value">Page {previewPage}</strong>
              </div>
              <button
                type="button"
                className="chip-btn"
                onClick={() => handleCopy(`Page ${previewPage}`)}
              >
                Copy
              </button>
            </div>
          )}

          <div className="drawer-actions">
            {book && (
              <button
                type="button"
                className="link-btn"
                onClick={() => onEditBook(book)}
              >
                Edit book info
              </button>
            )}
            <div className="book-actions">
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => {
                  setDraftPage(String(item.book_page ?? 1))
                  setDraftTime(item.audiobook_time || '00:00:00')
                  setDrawerOpen(false)
                }}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn btn-primary btn-sm"
                disabled={saving}
                onClick={handleSave}
              >
                {saving ? 'Saving...' : 'Save Sync'}
              </button>
            </div>
          </div>
        </div>
      )}
    </article>
  )
}
