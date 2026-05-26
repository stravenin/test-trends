package stoplist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrAlreadyExists = errors.New("stop word already exists")
	ErrNotFound      = errors.New("stop word not found")
)

type Word struct {
	ID        int64     `json:"id"`
	Word      string    `json:"word"`
	CreatedAt time.Time `json:"created_at"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]Word, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, word, created_at
		FROM stop_words
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("list stop words: %w", err)
	}
	defer rows.Close()

	var words []Word
	for rows.Next() {
		var word Word
		if err := rows.Scan(&word.ID, &word.Word, &word.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan stop word: %w", err)
		}
		words = append(words, word)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stop words: %w", err)
	}

	return words, nil
}

func (r *Repository) Add(ctx context.Context, word string) (Word, error) {
	var created Word
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO stop_words (word)
		VALUES ($1)
		RETURNING id, word, created_at
	`, word).Scan(&created.ID, &created.Word, &created.CreatedAt)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return Word{}, ErrAlreadyExists
		}
		return Word{}, fmt.Errorf("add stop word: %w", err)
	}

	return created, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM stop_words
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("delete stop word %d: %w", id, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete stop word %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}
