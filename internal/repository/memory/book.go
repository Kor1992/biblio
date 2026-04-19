package memory

import (
	"github.com/Kor1992/biblio/internal/domain"
	"github.com/Kor1992/biblio/internal/repository"
	"context"
	"sync"
)

type BookRepo struct {
	mtx    sync.RWMutex
	books  map[int]*domain.Book
	lastId int
}

func NewBookRepo() *BookRepo {
	return &BookRepo{
		books:  make(map[int]*domain.Book),
		lastId: 0,
	}
}

func (r *BookRepo) Create(ctx context.Context, book *domain.Book) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	r.lastId++
	book.ID = r.lastId

	r.books[book.ID] = book

	return nil
}

func (r *BookRepo) GetByID(ctx context.Context, id int) (*domain.Book, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	book, ok := r.books[id]
	if !ok {
		return nil, repository.ErrNotFound
	}

	return book, nil
}

func (r *BookRepo) List(ctx context.Context) ([]*domain.Book, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	result := make([]*domain.Book, 0, len(r.books))

	for _, v := range r.books {
		result = append(result, v)
	}

	return result, nil

}

func (r *BookRepo) Update(ctx context.Context, book *domain.Book) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, ok := r.books[book.ID]; !ok {
		return repository.ErrNotFound
	}

	r.books[book.ID] = book
	return nil
}

func (r *BookRepo) Delete(ctx context.Context, id int) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, ok := r.books[id]; !ok {
		return repository.ErrNotFound
	}

	delete(r.books, id)
	return nil

}
