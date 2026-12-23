-- Migration: Add rich metadata fields, allow nullable ISBN for manual books,
-- and move orphan book/audiobook cleanup out of DB triggers into progress service.

ALTER TABLE books ALTER COLUMN isbn DROP NOT NULL;
UPDATE books SET isbn = NULL WHERE isbn = '';

ALTER TABLE books ADD COLUMN IF NOT EXISTS author TEXT;
ALTER TABLE books ADD COLUMN IF NOT EXISTS cover_url TEXT;
ALTER TABLE books ADD COLUMN IF NOT EXISTS metadata_status TEXT NOT NULL DEFAULT 'ready';

-- Drop orphan book/audiobook triggers so service-level cleanup owns DB + Redis invalidation
DROP TRIGGER IF EXISTS cleanup_orphaned_books ON progress;
DROP TRIGGER IF EXISTS cleanup_orphaned_books_on_delete ON progress;
DROP TRIGGER IF EXISTS cleanup_orphaned_audiobooks_on_delete ON progress;
DROP TRIGGER IF EXISTS cleanup_orphaned_books_on_update ON progress;
DROP TRIGGER IF EXISTS cleanup_orphaned_audiobooks_on_update ON progress;
DROP FUNCTION IF EXISTS delete_orphaned_books();
DROP FUNCTION IF EXISTS delete_orphaned_audiobooks();
