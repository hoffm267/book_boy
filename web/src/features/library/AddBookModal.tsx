import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { createCatalogApi } from '../../api/catalog'
import { Modal } from '../../components/Modal'
import type { Book, ExternalBookResult } from '../../types'
import { sanitizeISBN } from '../../utils/conversion'
import { useAuth } from '../auth/AuthContext'

type Tab = 'search' | 'isbn' | 'manual'

interface AddBookModalProps {
  linkingToProgressId: number | null
  prefillTitle: string | null
  onClose: () => void
  onBookSelected: (book: Book, linkingToProgressId: number | null) => Promise<void>
}

export function AddBookModal({
  linkingToProgressId,
  prefillTitle,
  onClose,
  onBookSelected,
}: AddBookModalProps) {
  const { client } = useAuth()
  const catalogApi = useMemo(() => createCatalogApi(client), [client])

  const [tab, setTab] = useState<Tab>('search')
  const [query, setQuery] = useState(prefillTitle || '')
  const [localResults, setLocalResults] = useState<Book[]>([])
  const [externalResults, setExternalResults] = useState<ExternalBookResult[]>([])
  const [searching, setSearching] = useState(false)

  const [isbn, setIsbn] = useState('')
  const [manualTitle, setManualTitle] = useState(prefillTitle || '')
  const [manualAuthor, setManualAuthor] = useState('')
  const [manualPages, setManualPages] = useState('')
  const [manualIsbn, setManualIsbn] = useState('')

  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (tab !== 'search') return
    const trimmed = query.trim()
    if (trimmed.length < 2) {
      setLocalResults([])
      setExternalResults([])
      return
    }

    let cancelled = false
    const timer = window.setTimeout(async () => {
      setSearching(true)
      setError('')
      try {
        const [local, external] = await Promise.all([
          catalogApi.searchLocalBooks(trimmed).catch(() => [] as Book[]),
          catalogApi.searchExternalBooks(trimmed).catch(() => [] as ExternalBookResult[]),
        ])
        if (cancelled) return
        setLocalResults(Array.isArray(local) ? local : [])
        const localIsbns = new Set((local || []).map((b) => b.isbn).filter(Boolean))
        setExternalResults(
          (external || []).filter((ext) => !ext.isbn || !localIsbns.has(ext.isbn))
        )
      } finally {
        if (!cancelled) setSearching(false)
      }
    }, 300)

    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [query, tab, catalogApi])

  const handleSelectLocal = async (book: Book) => {
    setError('')
    setSubmitting(true)
    try {
      await onBookSelected(book, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to track book')
    } finally {
      setSubmitting(false)
    }
  }

  const handleSelectExternal = async (result: ExternalBookResult) => {
    setError('')
    setSubmitting(true)
    try {
      const saved = await catalogApi.createBook({
        isbn: result.isbn || undefined,
        title: result.title,
        author: result.author || undefined,
        total_pages: result.total_pages || 0,
        cover_url: result.cover_url || undefined,
      })
      await onBookSelected(saved, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add book')
    } finally {
      setSubmitting(false)
    }
  }

  const handleIsbnSubmit = async (e: FormEvent) => {
    e.preventDefault()
    const clean = sanitizeISBN(isbn)
    if (clean.length < 10) {
      setError('Please enter a valid 10- or 13-digit ISBN')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const saved = await catalogApi.createBook({ isbn: clean })
      await onBookSelected(saved, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add book by ISBN')
    } finally {
      setSubmitting(false)
    }
  }

  const handleManualSubmit = async (e: FormEvent) => {
    e.preventDefault()
    const pages = parseInt(manualPages, 10)
    if (!manualTitle.trim() || Number.isNaN(pages) || pages < 1) {
      setError('Title and a positive page count are required')
      return
    }
    setError('')
    setSubmitting(true)
    try {
      const cleanIsbn = sanitizeISBN(manualIsbn)
      const saved = await catalogApi.createBook({
        title: manualTitle.trim(),
        author: manualAuthor.trim() || undefined,
        total_pages: pages,
        isbn: cleanIsbn || undefined,
      })
      await onBookSelected(saved, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add book')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      title={linkingToProgressId ? 'Link Physical Book' : 'Add Physical Book'}
      onClose={onClose}
    >
      <div className="modal-tabs" role="tablist">
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'search'}
          className={`modal-tab ${tab === 'search' ? 'active' : ''}`}
          onClick={() => setTab('search')}
        >
          Search
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'isbn'}
          className={`modal-tab ${tab === 'isbn' ? 'active' : ''}`}
          onClick={() => setTab('isbn')}
        >
          By ISBN
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'manual'}
          className={`modal-tab ${tab === 'manual' ? 'active' : ''}`}
          onClick={() => setTab('manual')}
        >
          Manual
        </button>
      </div>

      {error && <div className="error">{error}</div>}

      {tab === 'search' && (
        <div>
          <div className="form-group">
            <label>Search by title or author</label>
            <input
              type="search"
              placeholder="e.g., Dune, Project Hail Mary, Frank Herbert..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              autoFocus
            />
          </div>

          {searching && <p className="search-hint">Searching catalog &amp; OpenLibrary...</p>}

          {!searching && query.trim().length >= 2 && localResults.length === 0 && externalResults.length === 0 && (
            <p className="search-hint">
              No matches found. Try the{' '}
              <button type="button" className="link-btn" onClick={() => setTab('isbn')}>
                By ISBN
              </button>{' '}
              or{' '}
              <button type="button" className="link-btn" onClick={() => setTab('manual')}>
                Manual
              </button>{' '}
              tab.
            </p>
          )}

          {localResults.length > 0 && (
            <div className="search-section">
              <p className="search-section-label">In Book Boy Catalog</p>
              <ul className="search-results">
                {localResults.map((b) => (
                  <li key={`local-${b.id}`}>
                    <button
                      type="button"
                      className="search-result-btn"
                      disabled={submitting}
                      onClick={() => handleSelectLocal(b)}
                    >
                      {b.cover_url ? (
                        <img src={b.cover_url} alt="" className="search-thumb" />
                      ) : (
                        <div className="search-thumb search-thumb-fallback">{b.title.slice(0, 1)}</div>
                      )}
                      <div className="search-result-text">
                        <strong>{b.title}</strong>
                        <span>
                          {[b.author, b.total_pages > 0 ? `${b.total_pages} pages` : null]
                            .filter(Boolean)
                            .join(' · ')}
                        </span>
                      </div>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}

          {externalResults.length > 0 && (
            <div className="search-section">
              <p className="search-section-label">OpenLibrary Results</p>
              <ul className="search-results">
                {externalResults.map((ext, idx) => (
                  <li key={`ext-${ext.isbn || ext.title}-${idx}`}>
                    <button
                      type="button"
                      className="search-result-btn"
                      disabled={submitting}
                      onClick={() => handleSelectExternal(ext)}
                    >
                      {ext.cover_url ? (
                        <img src={ext.cover_url} alt="" className="search-thumb" />
                      ) : (
                        <div className="search-thumb search-thumb-fallback">{ext.title.slice(0, 1)}</div>
                      )}
                      <div className="search-result-text">
                        <strong>{ext.title}</strong>
                        <span>
                          {[
                            ext.author,
                            ext.total_pages > 0 ? `${ext.total_pages} pages` : 'Pages via ISBN worker',
                          ]
                            .filter(Boolean)
                            .join(' · ')}
                        </span>
                      </div>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      )}

      {tab === 'isbn' && (
        <form onSubmit={handleIsbnSubmit}>
          <div className="form-group">
            <label>ISBN-10 or ISBN-13 *</label>
            <input
              type="text"
              placeholder="e.g., 978-0-14-312755-0"
              value={isbn}
              onChange={(e) => setIsbn(e.target.value)}
              required
              autoFocus
            />
            <p className="field-help">
              Title, author, page count, and cover art are fetched asynchronously via RabbitMQ and streamed live to your shelf.
            </p>
          </div>

          <div className="modal-actions">
            <button type="button" onClick={onClose} className="btn btn-ghost">
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Adding...' : 'Fetch & Track'}
            </button>
          </div>
        </form>
      )}

      {tab === 'manual' && (
        <form onSubmit={handleManualSubmit}>
          <div className="form-group">
            <label>Title *</label>
            <input
              type="text"
              value={manualTitle}
              onChange={(e) => setManualTitle(e.target.value)}
              required
              autoFocus
            />
          </div>

          <div className="form-group">
            <label>Author (optional)</label>
            <input
              type="text"
              value={manualAuthor}
              onChange={(e) => setManualAuthor(e.target.value)}
            />
          </div>

          <div className="form-group">
            <label>Total Pages *</label>
            <input
              type="number"
              min={1}
              value={manualPages}
              onChange={(e) => setManualPages(e.target.value)}
              required
            />
          </div>

          <div className="form-group">
            <label>ISBN (optional — used for cover art)</label>
            <input
              type="text"
              placeholder="Optional"
              value={manualIsbn}
              onChange={(e) => setManualIsbn(e.target.value)}
            />
          </div>

          <div className="modal-actions">
            <button type="button" onClick={onClose} className="btn btn-ghost">
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Saving...' : 'Save Book'}
            </button>
          </div>
        </form>
      )}
    </Modal>
  )
}
