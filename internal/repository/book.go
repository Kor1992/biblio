package repository

import (
	"github.com/Kor1992/biblio/internal/domain"
	"context"
	"errors"
)

var ErrNotFound = errors.New("book not found")

type BookRepository interface {
	Create(ctx context.Context, book *domain.Book) error
	GetByID(ctx context.Context, id int) (*domain.Book, error)
	List(ctx context.Context) ([]*domain.Book, error)
	Update(ctx context.Context, book *domain.Book) error
	Delete(ctx context.Context, id int) error
}
