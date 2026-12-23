package catalog

import (
	"database/sql"
	"encoding/json"
)

type AudiobookRepository interface {
	GetAll() ([]Audiobook, error)
	GetByID(id int) (*Audiobook, error)
	GetByASIN(asin string) (*Audiobook, error)
	Create(audiobook *Audiobook) (int, error)
	Update(audiobook *Audiobook) error
	Delete(id int) error
	SearchByTitle(query string) ([]Audiobook, error)
}

type postgresAudiobookRepo struct {
	db *sql.DB
}

func NewAudiobookRepository(db *sql.DB) AudiobookRepository {
	return &postgresAudiobookRepo{db: db}
}

const audiobookSelectCols = `id, COALESCE(asin, ''), COALESCE(title, ''), COALESCE(author, ''), COALESCE(narrator, ''), total_length, COALESCE(cover_url, ''), chapters, COALESCE(metadata_status, 'ready')`

func scanAudiobook(scanner interface{ Scan(dest ...any) error }) (Audiobook, error) {
	var a Audiobook
	var chaptersRaw []byte
	err := scanner.Scan(
		&a.ID, &a.ASIN, &a.Title, &a.Author, &a.Narrator,
		&a.TotalLength, &a.CoverURL, &chaptersRaw, &a.MetadataStatus,
	)
	if err != nil {
		return a, err
	}
	if len(chaptersRaw) > 0 {
		_ = json.Unmarshal(chaptersRaw, &a.Chapters)
	}
	return a, nil
}

func marshalChapters(chapters []AudiobookChapter) any {
	if len(chapters) == 0 {
		return nil
	}
	b, err := json.Marshal(chapters)
	if err != nil {
		return nil
	}
	return b
}

func (r *postgresAudiobookRepo) GetAll() ([]Audiobook, error) {
	rows, err := r.db.Query("SELECT " + audiobookSelectCols + " FROM audiobooks ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audiobooks := make([]Audiobook, 0)
	for rows.Next() {
		a, err := scanAudiobook(rows)
		if err != nil {
			return nil, err
		}
		audiobooks = append(audiobooks, a)
	}
	return audiobooks, rows.Err()
}

func (r *postgresAudiobookRepo) GetByID(id int) (*Audiobook, error) {
	a, err := scanAudiobook(r.db.QueryRow("SELECT "+audiobookSelectCols+" FROM audiobooks WHERE id = $1", id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *postgresAudiobookRepo) GetByASIN(asin string) (*Audiobook, error) {
	if asin == "" {
		return nil, nil
	}
	a, err := scanAudiobook(r.db.QueryRow("SELECT "+audiobookSelectCols+" FROM audiobooks WHERE asin = $1", asin))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *postgresAudiobookRepo) Create(audiobook *Audiobook) (int, error) {
	status := audiobook.MetadataStatus
	if status == "" {
		status = MetadataStatusReady
	}
	var id int
	err := r.db.QueryRow(
		`INSERT INTO audiobooks (asin, title, author, narrator, total_length, cover_url, chapters, metadata_status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id`,
		nullString(audiobook.ASIN),
		audiobook.Title,
		nullString(audiobook.Author),
		nullString(audiobook.Narrator),
		audiobook.TotalLength,
		nullString(audiobook.CoverURL),
		marshalChapters(audiobook.Chapters),
		string(status),
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *postgresAudiobookRepo) Update(audiobook *Audiobook) error {
	status := audiobook.MetadataStatus
	if status == "" {
		status = MetadataStatusReady
	}
	_, err := r.db.Exec(
		`UPDATE audiobooks
		 SET asin = $1, title = $2, author = $3, narrator = $4, total_length = $5, cover_url = $6, chapters = $7, metadata_status = $8
		 WHERE id = $9`,
		nullString(audiobook.ASIN),
		audiobook.Title,
		nullString(audiobook.Author),
		nullString(audiobook.Narrator),
		audiobook.TotalLength,
		nullString(audiobook.CoverURL),
		marshalChapters(audiobook.Chapters),
		string(status),
		audiobook.ID,
	)
	return err
}

func (r *postgresAudiobookRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM audiobooks WHERE id = $1", id)
	return err
}

func (r *postgresAudiobookRepo) SearchByTitle(query string) ([]Audiobook, error) {
	rows, err := r.db.Query(
		"SELECT "+audiobookSelectCols+" FROM audiobooks WHERE title % $1 OR title ILIKE '%' || $1 || '%' ORDER BY similarity(COALESCE(title, ''), $1) DESC LIMIT 10",
		query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	audiobooks := make([]Audiobook, 0)
	for rows.Next() {
		a, err := scanAudiobook(rows)
		if err != nil {
			return nil, err
		}
		audiobooks = append(audiobooks, a)
	}
	return audiobooks, rows.Err()
}
