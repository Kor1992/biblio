package service

import (
	"github.com/Kor1992/biblio/internal/domain"
	"github.com/Kor1992/biblio/internal/repository"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockBookRepo struct {
	books  map[int]*domain.Book
	lastID int
}

func NewMockBookRepo() *MockBookRepo {
	return &MockBookRepo{
		books:  make(map[int]*domain.Book),
		lastID: 0,
	}
}

func (m *MockBookRepo) Create(ctx context.Context, book *domain.Book) error {
	m.lastID++
	book.ID = m.lastID
	m.books[book.ID] = book
	return nil
}

func (m *MockBookRepo) GetByID(ctx context.Context, id int) (*domain.Book, error) {
	book, ok := m.books[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return book, nil
}

func (m *MockBookRepo) List(ctx context.Context) ([]*domain.Book, error) {
	result := make([]*domain.Book, 0, len(m.books))
	for _, b := range m.books {
		result = append(result, b)
	}
	return result, nil
}

func (m *MockBookRepo) Update(ctx context.Context, book *domain.Book) error {
	if _, ok := m.books[book.ID]; !ok {
		return repository.ErrNotFound
	}
	m.books[book.ID] = book
	return nil
}

func (m *MockBookRepo) Delete(ctx context.Context, id int) error {
	if _, ok := m.books[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.books, id)
	return nil
}

func TestBookService_Create(t *testing.T) {
	// Arrange (подготовка)
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	author := "Лев Толстой"
	book := &domain.Book{
		Title:  "Война и мир",
		Author: &author,
		Year:   1869,
	}

	// Act (действие)
	err := svc.Create(ctx, book)

	// Assert (проверка)
	assert.NoError(t, err)
	assert.Equal(t, 1, book.ID)
	assert.Equal(t, "available", book.Status)
}

func TestBookService_Create_EmptyTitle(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	book := &domain.Book{
		Title: "",
		Year:  2020,
	}

	err := svc.Create(ctx, book)

	assert.ErrorIs(t, err, ErrEmptyTitle)
}

func TestBookService_GetByID_NotFound(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	_, err := svc.GetByID(ctx, 999)

	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestBookService_Update(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	// Сначала создаём книгу
	author := "Толстой"
	book := &domain.Book{Title: "Война и мир", Author: &author, Year: 1869}
	svc.Create(ctx, book)

	// Обновляем
	newAuthor := "Лев Толстой"
	book.Author = &newAuthor
	err := svc.Update(ctx, book)

	assert.NoError(t, err)

	// Проверяем
	updated, _ := svc.GetByID(ctx, book.ID)
	assert.Equal(t, "Лев Толстой", *updated.Author)
}

func TestBookService_Delete(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	author := "Толстой"
	book := &domain.Book{Title: "Война и мир", Author: &author, Year: 1869}
	svc.Create(ctx, book)

	err := svc.Delete(ctx, book.ID)
	assert.NoError(t, err)

	_, err = svc.GetByID(ctx, book.ID)
	assert.ErrorIs(t, err, repository.ErrNotFound)
}

func TestBookService_SetStatus(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	author := "Толстой"
	book := &domain.Book{Title: "Война и мир", Author: &author, Year: 1869}
	svc.Create(ctx, book)

	err := svc.SetStatus(ctx, book.ID, "borrowed")
	assert.NoError(t, err)

	updated, _ := svc.GetByID(ctx, book.ID)
	assert.Equal(t, "borrowed", updated.Status)
}

func TestBookService_SetStatus_Invalid(t *testing.T) {
	repo := NewMockBookRepo()
	svc := NewBookService(repo)
	ctx := context.Background()

	author := "Толстой"
	book := &domain.Book{Title: "Война и мир", Author: &author, Year: 1869}
	svc.Create(ctx, book)

	err := svc.SetStatus(ctx, book.ID, "lost")
	assert.ErrorIs(t, err, ErrInvalidStatus)
}
