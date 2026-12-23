import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { createCatalogApi } from '../../api/catalog'
import { DurationInput } from '../../components/DurationInput'
import { Modal } from '../../components/Modal'
import type { Audiobook, ExternalAudiobookResult } from '../../types'
import { formatRuntimeMinutes, parseHMSToSeconds } from '../../utils/conversion'
import { useAuth } from '../auth/AuthContext'

type Tab = 'search' | 'manual'

interface AddAudiobookModalProps {
  linkingToProgressId: number | null
  prefillTitle: string | null
  onClose: () => void
  onAudiobookSelected: (audiobook: Audiobook, linkingToProgressId: number | null) => Promise<void>
}

export function AddAudiobookModal({
  linkingToProgressId,
  prefillTitle,
  onClose,
  onAudiobookSelected,
}: AddAudiobookModalProps) {
  const { client } = useAuth()
  const catalogApi = useMemo(() => createCatalogApi(client), [client])

  const [tab, setTab] = useState<Tab>('search')
  const [query, setQuery] = useState(prefillTitle || '')
  const [localResults, setLocalResults] = useState<Audiobook[]>([])
  const [externalResults, setExternalResults] = useState<ExternalAudiobookResult[]>([])
  const [searching, setSearching] = useState(false)

  const [manualTitle, setManualTitle] = useState(prefillTitle || '')
  const [manualNarrator, setManualNarrator] = useState('')
  const [totalLength, setTotalLength] = useState('10:00:00')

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
          catalogApi.searchLocalAudiobooks(trimmed).catch(() => [] as Audiobook[]),
          catalogApi.searchExternalAudiobooks(trimmed).catch(() => [] as ExternalAudiobookResult[]),
        ])
        if (cancelled) return
        setLocalResults(Array.isArray(local) ? local : [])
        const localAsins = new Set((local || []).map((a) => a.asin).filter(Boolean))
        setExternalResults(
          (external || []).filter((ext) => !ext.asin || !localAsins.has(ext.asin))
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

  const handleSelectLocal = async (audiobook: Audiobook) => {
    setError('')
    setSubmitting(true)
    try {
      await onAudiobookSelected(audiobook, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to track audiobook')
    } finally {
      setSubmitting(false)
    }
  }

  const handleSelectExternal = async (ext: ExternalAudiobookResult) => {
    setError('')
    setSubmitting(true)
    try {
      const saved = await catalogApi.createAudiobook({
        asin: ext.asin || undefined,
        title: ext.title,
        author: ext.author || undefined,
        narrator: ext.narrator || undefined,
        total_length: ext.total_length,
        cover_url: ext.cover_url || undefined,
      })
      await onAudiobookSelected(saved, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add audiobook')
    } finally {
      setSubmitting(false)
    }
  }

  const handleManualSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (!manualTitle.trim()) {
      setError('Title is required')
      return
    }
    if (parseHMSToSeconds(totalLength) <= 0) {
      setError('Total duration must be greater than 0')
      return
    }

    setError('')
    setSubmitting(true)
    try {
      const saved = await catalogApi.createAudiobook({
        title: manualTitle.trim(),
        narrator: manualNarrator.trim() || undefined,
        total_length: totalLength,
      })
      await onAudiobookSelected(saved, linkingToProgressId)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create audiobook')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      title={linkingToProgressId ? 'Link Audiobook' : 'Add Audiobook'}
      onClose={onClose}
    >
      <div className="modal-tabs modal-tabs-2" role="tablist">
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'search'}
          className={`modal-tab ${tab === 'search' ? 'active' : ''}`}
          onClick={() => setTab('search')}
        >
          Search Audible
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
            <label>Search audiobooks by title, author, or narrator</label>
            <input
              type="search"
              placeholder="e.g., Dune, Project Hail Mary, Rob Inglis..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              autoFocus
            />
            <p className="field-help">
              Auto-fills narrator, exact runtime, cover art, and fetches chapter timestamps in the background.
            </p>
          </div>

          {searching && <p className="search-hint">Searching catalog &amp; Audible...</p>}

          {!searching && query.trim().length >= 2 && localResults.length === 0 && externalResults.length === 0 && (
            <p className="search-hint">
              No matches found. You can add it in the{' '}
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
                {localResults.map((a) => (
                  <li key={`local-${a.id}`}>
                    <button
                      type="button"
                      className="search-result-btn"
                      disabled={submitting}
                      onClick={() => handleSelectLocal(a)}
                    >
                      {a.cover_url ? (
                        <img src={a.cover_url} alt="" className="search-thumb search-thumb-square" />
                      ) : (
                        <div className="search-thumb search-thumb-square search-thumb-fallback">
                          {a.title.slice(0, 1)}
                        </div>
                      )}
                      <div className="search-result-text">
                        <strong>{a.title}</strong>
                        <span>
                          {[a.narrator ? `Narrated by ${a.narrator}` : null, a.total_length]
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
              <p className="search-section-label">Audible Catalog</p>
              <ul className="search-results">
                {externalResults.map((ext, idx) => (
                  <li key={`ext-${ext.asin || ext.title}-${idx}`}>
                    <button
                      type="button"
                      className="search-result-btn"
                      disabled={submitting}
                      onClick={() => handleSelectExternal(ext)}
                    >
                      {ext.cover_url ? (
                        <img src={ext.cover_url} alt="" className="search-thumb search-thumb-square" />
                      ) : (
                        <div className="search-thumb search-thumb-square search-thumb-fallback">
                          {ext.title.slice(0, 1)}
                        </div>
                      )}
                      <div className="search-result-text">
                        <strong>{ext.title}</strong>
                        <span>
                          {[
                            ext.narrator ? `Narrated by ${ext.narrator}` : ext.author,
                            formatRuntimeMinutes(ext.runtime_length_min) || ext.total_length,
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

      {tab === 'manual' && (
        <form onSubmit={handleManualSubmit}>
          <div className="form-group">
            <label>Title *</label>
            <input
              type="text"
              value={manualTitle}
              onChange={(e) => setManualTitle(e.target.value)}
              placeholder="e.g., Dune"
              required
              autoFocus
            />
          </div>

          <div className="form-group">
            <label>Narrator (optional)</label>
            <input
              type="text"
              value={manualNarrator}
              onChange={(e) => setManualNarrator(e.target.value)}
              placeholder="e.g., Simon Vance"
            />
          </div>

          <div className="form-group">
            <label>Total Length *</label>
            <DurationInput value={totalLength} onChange={setTotalLength} />
          </div>

          <div className="modal-actions">
            <button type="button" onClick={onClose} className="btn btn-ghost">
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={submitting}>
              {submitting ? 'Saving...' : 'Save Audiobook'}
            </button>
          </div>
        </form>
      )}
    </Modal>
  )
}
