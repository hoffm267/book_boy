-- Migration: Add rich audiobook metadata fields (ASIN, author, narrator, cover, chapters)
-- for Audible catalog search and Audnexus chapter-aware synchronization.

ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS asin TEXT UNIQUE;
ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS author TEXT;
ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS narrator TEXT;
ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS cover_url TEXT;
ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS chapters JSONB;
ALTER TABLE audiobooks ADD COLUMN IF NOT EXISTS metadata_status TEXT NOT NULL DEFAULT 'ready';

UPDATE audiobooks
SET author = 'Frank Herbert', narrator = 'Scott Brick & Full Cast'
WHERE title = 'Dune' AND (narrator IS NULL OR narrator = '');

UPDATE audiobooks
SET author = 'George Orwell', narrator = 'Simon Prebble'
WHERE title = '1984' AND (narrator IS NULL OR narrator = '');
