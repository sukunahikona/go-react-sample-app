package repository

import (
	"context"
	"database/sql"
	"fmt"

	"go-react-sample-app/book/entity"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) List(ctx context.Context, keyword string, limit, offset int) ([]entity.Book, int, error) {
	where := ""
	args := []any{}

	if keyword != "" {
		where = "WHERE title ILIKE $1 OR author ILIKE $1"
		args = append(args, "%"+keyword+"%")
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM books %s", where)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	listQuery := fmt.Sprintf(
		"SELECT id, title, author, published_year FROM books %s ORDER BY id LIMIT $%d OFFSET $%d",
		where, limitArg, offsetArg,
	)
	rows, err := r.db.QueryContext(ctx, listQuery, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	books := make([]entity.Book, 0, limit)
	for rows.Next() {
		var b entity.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.PublishedYear); err != nil {
			return nil, 0, err
		}
		books = append(books, b)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return books, total, nil
}
