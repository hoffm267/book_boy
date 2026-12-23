package catalog

import "database/sql"

type BookRepository interface {
	GetAll() ([]Book, error)
	GetByID(id int) (*Book, error)
	GetByISBN(isbn string) (*Book, error)
	Create(book *Book) (int, error)
	Update(book *Book) error
	Delete(id int) error
	SearchByTitle(query string) ([]Book, error)
}

type postgresBookRepo struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) BookRepository {
	return &postgresBookRepo{db: db}
}

const bookSelectCols = `id, COALESCE(isbn, ''), COALESCE(title, ''), COALESCE(author, ''), COALESCE(total_pages, 0), COALESCE(cover_url, ''), COALESCE(metadata_status, 'ready')`

func scanBook(scanner interface{ Scan(dest ...any) error }) (Book, error) {
	var b Book
	err := scanner.Scan(&b.ID, &b.ISBN, &b.Title, &b.Author, &b.TotalPages, &b.CoverURL, &b.MetadataStatus)
	return b, err
}

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func (r *postgresBookRepo) GetAll() ([]Book, error) {
	rows, err := r.db.Query("SELECT " + bookSelectCols + " FROM books ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]Book, 0)
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func (r *postgresBookRepo) GetByID(id int) (*Book, error) {
	b, err := scanBook(r.db.QueryRow("SELECT "+bookSelectCols+" FROM books WHERE id = $1", id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *postgresBookRepo) GetByISBN(isbn string) (*Book, error) {
	if isbn == "" {
		return nil, nil
	}
	b, err := scanBook(r.db.QueryRow("SELECT "+bookSelectCols+" FROM books WHERE isbn = $1", isbn))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *postgresBookRepo) Create(book *Book) (int, error) {
	status := book.MetadataStatus
	if status == "" {
		status = MetadataStatusReady
	}
	var id int
	err := r.db.QueryRow(
		`INSERT INTO books (isbn, title, author, total_pages, cover_url, metadata_status)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		nullString(book.ISBN),
		book.Title,
		nullString(book.Author),
		book.TotalPages,
		nullString(book.CoverURL),
		string(status),
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *postgresBookRepo) Update(book *Book) error {
	status := book.MetadataStatus
	if status == "" {
		status = MetadataStatusReady
	}
	_, err := r.db.Exec(
		`UPDATE books
		 SET isbn = $1, title = $2, author = $3, total_pages = $4, cover_url = $5, metadata_status = $6
		 WHERE id = $7`,
		nullString(book.ISBN),
		book.Title,
		nullString(book.Author),
		book.TotalPages,
		nullString(book.CoverURL),
		string(status),
		book.ID,
	)
	return err
}

func (r *postgresBookRepo) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM books WHERE id = $1", id)
	return err
}

func (r *postgresBookRepo) SearchByTitle(query string) ([]Book, error) {
	rows, err := r.db.Query(
		"SELECT "+bookSelectCols+" FROM books WHERE title % $1 OR title ILIKE '%' || $1 || '%' ORDER BY similarity(COALESCE(title, ''), $1) DESC LIMIT 10",
		query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]Book, 0)
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}
