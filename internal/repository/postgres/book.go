package postgres

import (
	"github.com/Kor1992/biblio/internal/domain"
	"github.com/Kor1992/biblio/internal/repository"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookRepo struct {
	db *pgxpool.Pool
}

func NewBookRepo(db *pgxpool.Pool) *BookRepo {
	return &BookRepo{
		db: db,
	}
}

func (r *BookRepo) Create(ctx context.Context, book *domain.Book) error {
	query := `
	INSERT INTO biblio.books (title, author, year, status)
	VALUES ($1, $2, $3, $4)
	RETURNING id;
	`

	return r.db.QueryRow(ctx, query, book.Title, book.Author, book.Year, book.Status).Scan(&book.ID)
}

func (r *BookRepo) GetByID(ctx context.Context, id int) (*domain.Book, error) {
	query := `
		SELECT id, title, author, year, status 
		FROM biblio.books
		WHERE id = $1;
	`

	book := &domain.Book{}
	err := r.db.QueryRow(ctx, query, id).Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Status)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}

	return book, nil
}

func (r *BookRepo) List(ctx context.Context) ([]*domain.Book, error) {
	query := `
	SELECT id, title, author, year, status 
	FROM biblio.books
	ORDER BY id;
	`
	rows, err := r.db.Query(ctx, query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []*domain.Book

	for rows.Next() {
		book := &domain.Book{}
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Status)
		if err != nil {
			return nil, err
		}

		books = append(books, book)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	return books, nil

}

func (r *BookRepo) Update(ctx context.Context, book *domain.Book) error {
	query := `
	UPDATE biblio.books
	SET title = $1, author = $2, year = $3, status = $4
	WHERE id = $5; 
	`

	result, err := r.db.Exec(ctx, query, book.Title, book.Author, book.Year, book.Status, book.ID)
	if err != nil {
		return err
	}

	rows := result.RowsAffected()
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *BookRepo) Delete(ctx context.Context, id int) error {
	query := `
	DELETE FROM biblio.books
	WHERE id = $1
	`
	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	rows := result.RowsAffected()
	if rows == 0 {
		return repository.ErrNotFound
	}
	return nil

}
