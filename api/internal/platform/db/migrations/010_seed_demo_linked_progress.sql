-- Migration: Enrich seeded demo books with authors/covers and link audiobooks
-- so the demo account immediately showcases cross-format synchronization.

UPDATE books
SET
    author = 'J.R.R. Tolkien',
    cover_url = 'https://covers.openlibrary.org/b/isbn/9780544003415-M.jpg',
    metadata_status = 'ready'
WHERE isbn = '9780544003415' AND (author IS NULL OR author = '');

UPDATE books
SET
    author = 'George Orwell',
    cover_url = 'https://covers.openlibrary.org/b/isbn/9780451524935-M.jpg',
    metadata_status = 'ready'
WHERE isbn = '9780451524935' AND (author IS NULL OR author = '');

UPDATE books
SET
    author = 'Harper Lee',
    cover_url = 'https://covers.openlibrary.org/b/isbn/9780061120084-M.jpg',
    metadata_status = 'ready'
WHERE isbn = '9780061120084' AND (author IS NULL OR author = '');

UPDATE books
SET
    author = 'Frank Herbert',
    cover_url = 'https://covers.openlibrary.org/b/isbn/9780143127550-M.jpg',
    metadata_status = 'ready'
WHERE isbn = '9780143127550' AND (author IS NULL OR author = '');

UPDATE books
SET
    author = 'J.D. Salinger',
    cover_url = 'https://covers.openlibrary.org/b/isbn/9780316769174-M.jpg',
    metadata_status = 'ready'
WHERE isbn = '9780316769174' AND (author IS NULL OR author = '');

DO $$
DECLARE
    demo_user_id INTEGER;
    dune_book_id INTEGER;
    dune_audio_id INTEGER;
    orwell_book_id INTEGER;
    orwell_audio_id INTEGER;
BEGIN
    SELECT id INTO demo_user_id FROM users WHERE email = 'demo@bookboy.app';
    IF demo_user_id IS NULL THEN
        RETURN;
    END IF;

    -- Link Dune (page 150 / 688 <-> 04:33:42 / 21:02:00)
    SELECT id INTO dune_book_id FROM books WHERE isbn = '9780143127550';
    IF dune_book_id IS NOT NULL THEN
        SELECT id INTO dune_audio_id FROM audiobooks WHERE title = 'Dune' LIMIT 1;
        IF dune_audio_id IS NULL THEN
            INSERT INTO audiobooks (title, total_length)
            VALUES ('Dune', INTERVAL '21 hours 2 minutes')
            RETURNING id INTO dune_audio_id;
        END IF;

        UPDATE progress
        SET audiobook_id = dune_audio_id,
            audiobook_time = COALESCE(audiobook_time, INTERVAL '4 hours 33 minutes 42 seconds')
        WHERE user_id = demo_user_id
          AND book_id = dune_book_id
          AND audiobook_id IS NULL
          -- Skip if the demo user already tracks this audiobook separately (idx_progress_user_audiobook)
          AND NOT EXISTS (
              SELECT 1 FROM progress p
              WHERE p.user_id = demo_user_id AND p.audiobook_id = dune_audio_id
          );
    END IF;

    -- Link 1984 (page 200 / 328 <-> 06:55:02 / 11:22:00)
    SELECT id INTO orwell_book_id FROM books WHERE isbn = '9780451524935';
    IF orwell_book_id IS NOT NULL THEN
        SELECT id INTO orwell_audio_id FROM audiobooks WHERE title = '1984' LIMIT 1;
        IF orwell_audio_id IS NULL THEN
            INSERT INTO audiobooks (title, total_length)
            VALUES ('1984', INTERVAL '11 hours 22 minutes')
            RETURNING id INTO orwell_audio_id;
        END IF;

        UPDATE progress
        SET audiobook_id = orwell_audio_id,
            audiobook_time = COALESCE(audiobook_time, INTERVAL '6 hours 55 minutes 2 seconds')
        WHERE user_id = demo_user_id
          AND book_id = orwell_book_id
          AND audiobook_id IS NULL
          -- Skip if the demo user already tracks this audiobook separately (idx_progress_user_audiobook)
          AND NOT EXISTS (
              SELECT 1 FROM progress p
              WHERE p.user_id = demo_user_id AND p.audiobook_id = orwell_audio_id
          );
    END IF;
END $$;
