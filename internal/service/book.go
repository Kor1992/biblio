package service

import (
	"github.com/Kor1992/biblio/internal/domain"
	"github.com/Kor1992/biblio/internal/repository"
	"context"
	"errors"
	"fmt"
	"strings"
)

type BookService struct {
	repo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) *BookService {
	return &BookService{repo: repo}
}

var (
	ErrEmptyTitle    = errors.New("title cannot be empty")
	ErrEmptyAuthor   = errors.New("author cannot be empty")
	ErrInvalidYear   = errors.New("year must be greater than 0")
	ErrInvalidStatus = errors.New("status must be 'available' or 'borrowed'")
)

func (s *BookService) validate(book *domain.Book) error {
	if strings.TrimSpace(book.Title) == "" {
		return ErrEmptyTitle
	}
	if book.Author != nil && strings.TrimSpace(*book.Author) == "" {
		return ErrEmptyAuthor
	}

	if book.Year <= 0 {
		return ErrInvalidYear
	}

	return nil

}

func (s *BookService) Create(ctx context.Context, book *domain.Book) error {
	err := s.validate(book)
	if err != nil {
		return fmt.Errorf("service create error: %w", err)
	}
	if book.Status == "" {
		book.Status = "available"
	}
	return s.repo.Create(ctx, book)
}

func (s *BookService) GetByID(ctx context.Context, id int) (*domain.Book, error) {
	if id <= 0 {
		return nil, fmt.Errorf("id must be greate to the 0")
	}

	book, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return book, nil

}

func (s *BookService) List(ctx context.Context) ([]*domain.Book, error) {
	books, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (s *BookService) Update(ctx context.Context, book *domain.Book) error {
	existing, err := s.repo.GetByID(ctx, book.ID)
	if err != nil {
		return err
	}

	if book.Status == "" {
		book.Status = existing.Status
	}

	if err := s.validate(book); err != nil {
		return fmt.Errorf("not valid book: %w", err)
	}

	return s.repo.Update(ctx, book)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return fmt.Errorf("book is not in repository: %v", err)
		}
		return err
	}

	return nil
}
func (s *BookService) SetStatus(ctx context.Context, id int, status string) error {

	book, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if status != "available" && status != "borrowed" {
		return ErrInvalidStatus
	}

	book.Status = status
	return s.repo.Update(ctx, book)

}
