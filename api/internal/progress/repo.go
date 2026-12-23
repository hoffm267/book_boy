package progress

import (
	"database/sql"
	"encoding/json"

	"book_boy/api/internal/catalog"
	"book_boy/api/internal/platform/httpapi"
)

type Repository interface {
	ListEnrichedByUser(userID int) ([]EnrichedProgress, error)
	GetEnrichedByID(id int) (*EnrichedProgress, error)
	GetByID(id int) (*Progress, error)
	ExistsForUserBook(userID, bookID int) (bool, error)
	ExistsForUserAudiobook(userID, audiobookID int) (bool, error)
	Create(p *Progress) (int, error)
	Update(p *Progress) error
	Delete(id int) error
	CountByBookID(bookID int) (int, error)
	CountByAudiobookID(audiobookID int) (int, error)
}

type postgresRepo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &postgresRepo{db: db}
}

const enrichedSelectQuery = `
	SELECT
		p.id, p.user_id, p.book_id, p.audiobook_id, p.book_page, p.audiobook_time, p.created_at, p.updated_at,
		b.id, b.isbn, b.title, b.author, b.total_pages, b.cover_url, b.metadata_status,
		a.id, a.asin, a.title, a.author, a.narrator, a.total_length, a.cover_url, a.chapters, a.metadata_status
	FROM progress p
	LEFT JOIN books b ON p.book_id = b.id
	LEFT JOIN audiobooks a ON p.audiobook_id = a.id
`

func scanEnriched(scanner interface{ Scan(dest ...any) error }) (EnrichedProgress, error) {
	var e EnrichedProgress
	var bookID, bookTotalPages *int
	var bookISBN, bookTitle, bookAuthor, bookCoverURL, bookMetaStatus *string
	var audiobookID *int
	var audiobookASIN, audiobookTitle, audiobookAuthor, audiobookNarrator, audiobookCoverURL, audiobookMetaStatus *string
	var audiobookLength *httpapi.Duration
	var audiobookChaptersRaw []byte

	err := scanner.Scan(
		&e.ID, &e.UserID, &e.BookID, &e.AudiobookID, &e.BookPage, &e.AudiobookTime, &e.CreatedAt, &e.UpdatedAt,
		&bookID, &bookISBN, &bookTitle, &bookAuthor, &bookTotalPages, &bookCoverURL, &bookMetaStatus,
		&audiobookID, &audiobookASIN, &audiobookTitle, &audiobookAuthor, &audiobookNarrator, &audiobookLength, &audiobookCoverURL, &audiobookChaptersRaw, &audiobookMetaStatus,
	)
	if err != nil {
		return e, err
	}

	var totalPages int
	if bookID != nil {
		b := &catalog.Book{
			ID:             *bookID,
			MetadataStatus: catalog.MetadataStatusReady,
		}
		if bookISBN != nil {
			b.ISBN = *bookISBN
		}
		if bookTitle != nil {
			b.Title = *bookTitle
		}
		if bookAuthor != nil {
			b.Author = *bookAuthor
		}
		if bookTotalPages != nil {
			b.TotalPages = *bookTotalPages
			totalPages = *bookTotalPages
		}
		if bookCoverURL != nil {
			b.CoverURL = *bookCoverURL
		}
		if bookMetaStatus != nil && *bookMetaStatus != "" {
			b.MetadataStatus = catalog.MetadataStatus(*bookMetaStatus)
		}
		e.Book = b
	}

	var totalLength *httpapi.Duration
	if audiobookID != nil {
		a := &catalog.Audiobook{
			ID:             *audiobookID,
			TotalLength:    audiobookLength,
			MetadataStatus: catalog.MetadataStatusReady,
		}
		if audiobookASIN != nil {
			a.ASIN = *audiobookASIN
		}
		if audiobookTitle != nil {
			a.Title = *audiobookTitle
		}
		if audiobookAuthor != nil {
			a.Author = *audiobookAuthor
		}
		if audiobookNarrator != nil {
			a.Narrator = *audiobookNarrator
		}
		if audiobookCoverURL != nil {
			a.CoverURL = *audiobookCoverURL
		}
		if len(audiobookChaptersRaw) > 0 {
			_ = json.Unmarshal(audiobookChaptersRaw, &a.Chapters)
		}
		if audiobookMetaStatus != nil && *audiobookMetaStatus != "" {
			a.MetadataStatus = catalog.MetadataStatus(*audiobookMetaStatus)
		}
		e.Audiobook = a
		totalLength = audiobookLength
	}

	e.CompletionPercent = CalculateCompletionPercent(e.BookPage, totalPages, e.AudiobookTime, totalLength)
	return e, nil
}

func (r *postgresRepo) ListEnrichedByUser(userID int) ([]EnrichedProgress, error) {
	rows, err := r.db.Query(enrichedSelectQuery+" WHERE p.user_id = $1 ORDER BY p.updated_at DESC, p.id DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]EnrichedProgress, 0)
	for rows.Next() {
		item, err := scanEnriched(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

func (r *postgresRepo) GetEnrichedByID(id int) (*EnrichedProgress, error) {
	item, err := scanEnriched(r.db.QueryRow(enrichedSelectQuery+" WHERE p.id = $1", id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *postgresRepo) GetByID(id int) (*Progress, error) {
	var p Progress
	err := r.db.QueryRow(
		`SELECT id, user_id, book_id, audiobook_id, book_page, audiobook_time, created_at, updated_at
		 FROM progress WHERE id = $1`,
		id,
	).Scan(&p.ID, &p.UserID, &p.BookID, &p.AudiobookID, &p.BookPage, &p.AudiobookTime, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *postgresRepo) ExistsForUserBook(userID, bookID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM progress WHERE user_id = $1 AND book_id = $2)",
		userID, bookID,
	).Scan(&exists)
	return exists, err
}

func (r *postgresRepo) ExistsForUserAudiobook(userID, audiobookID int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM progress WHERE user_id = $1 AND audiobook_id = $2)",
		userID, audiobookID,
	).Scan(&exists)
	return exists, err
}

func (r *postgresRepo) Create(p *Progress) (int, error) {
	var id int
	err := r.db.QueryRow(
		`INSERT INTO progress (user_id, book_id, audiobook_id, book_page, audiobook_time)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		p.UserID, p.BookID, p.AudiobookID, p.BookPage, p.AudiobookTime,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *postgresRepo) Update(p *Progress) error {
	_, err := r.db.Exec(
		`UPDATE progress
		 SET book_id = $1, audiobook_id = $2, book_page = $3, audiobook_time = $4, updated_at = NOW()
		 WHERE id = $5`,
		p.BookID, p.AudiobookID, p.BookPage, p.AudiobookTime, p.ID,
	)
	return err
}

func (r *postgresRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM progress WHERE id = $1", id)
	return err
}

func (r *postgresRepo) CountByBookID(bookID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM progress WHERE book_id = $1", bookID).Scan(&count)
	return count, err
}

func (r *postgresRepo) CountByAudiobookID(audiobookID int) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM progress WHERE audiobook_id = $1", audiobookID).Scan(&count)
	return count, err
}
