import { useMemo, useState, type FormEvent } from 'react'
import { createCatalogApi } from '../../api/catalog'
import { Modal } from '../../components/Modal'
import type { Book } from '../../types'
import { useAuth } from '../auth/AuthContext'

interface EditBookModalProps {
  book: Book
  onClose: () => void
  onSaved: (book: Book) => void
}

export function EditBookModal({ book, onClose, onSaved }: EditBookModalProps) {
  const { client } = useAuth()
  const catalogApi = useMemo(() => createCatalogApi(client), [client])

  const [title, setTitle] = useState(book.title)
  const [author, setAuthor] = useState(book.author || '')
  const [totalPages, setTotalPages] = useState(book.total_pages > 0 ? String(book.total_pages) : '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    const pages = parseInt(totalPages, 10)
    if (!title.trim() || Number.isNaN(pages) || pages < 1) {
      setError('Title and a positive page count are required')
      return
    }
    setError('')
    setSaving(true)
    try {
      const updated = await catalogApi.updateBook(book.id, {
        isbn: book.isbn,
        title: title.trim(),
        author: author.trim() || undefined,
        total_pages: pages,
        cover_url: book.cover_url || undefined,
      })
      onSaved(updated)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update book')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal title="Edit Book Details" onClose={onClose}>
      {error && <div className="error">{error}</div>}
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>Title *</label>
          <input type="text" value={title} onChange={(e) => setTitle(e.target.value)} required autoFocus />
        </div>
        <div className="form-group">
          <label>Author</label>
          <input type="text" value={author} onChange={(e) => setAuthor(e.target.value)} />
        </div>
        <div className="form-group">
          <label>Total Pages *</label>
          <input
            type="number"
            min={1}
            value={totalPages}
            onChange={(e) => setTotalPages(e.target.value)}
            required
          />
        </div>
        <div className="modal-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="btn btn-primary" disabled={saving}>
            {saving ? 'Saving...' : 'Save Details'}
          </button>
        </div>
      </form>
    </Modal>
  )
}
