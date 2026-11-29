package service

import (
	"context"

	"go-react-sample-app/book/entity"
	"go-react-sample-app/book/repository"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

type BookService struct {
	repo *repository.BookRepository
}

func NewBookService(repo *repository.BookRepository) *BookService {
	return &BookService{repo: repo}
}

type BookPage struct {
	Books      []entity.Book
	Page       int
	Limit      int
	Total      int
	TotalPages int
}

func (s *BookService) List(ctx context.Context, keyword string, page, limit int) (BookPage, error) {
	if page < 1 {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	offset := (page - 1) * limit

	books, total, err := s.repo.List(ctx, keyword, limit, offset)
	if err != nil {
		return BookPage{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return BookPage{
		Books:      books,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
