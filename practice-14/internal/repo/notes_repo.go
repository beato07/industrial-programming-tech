package repo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type NotesRepo struct {
	pool *pgxpool.Pool
}

func NewNotesRepo(pool *pgxpool.Pool) *NotesRepo {
	return &NotesRepo{pool: pool}
}

// ListOffset — «плохая» пагинация на больших смещениях (ДО)
func (r *NotesRepo) ListOffset(ctx context.Context, offset, limit int) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, content, created_at
		FROM notes
		ORDER BY created_at DESC, id DESC
		OFFSET $1 LIMIT $2
	`, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// ListKeyset — курсорная пагинация (ПОСЛЕ)
func (r *NotesRepo) ListKeyset(ctx context.Context, lastCreatedAt *time.Time, lastID int64, limit int) ([]Note, error) {
	var (
		rows pgx.Rows
		err  error
	)

	if lastCreatedAt == nil || lastID <= 0 {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, content, created_at
			FROM notes
			ORDER BY created_at DESC, id DESC
			LIMIT $1
		`, limit)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, title, content, created_at
			FROM notes
			WHERE (created_at, id) < ($1, $2)
			ORDER BY created_at DESC, id DESC
			LIMIT $3
		`, *lastCreatedAt, lastID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// GetManyNPlusOne — проблема N+1: N одиночных запросов (ДО)
func (r *NotesRepo) GetManyNPlusOne(ctx context.Context, ids []int64) ([]Note, error) {
	result := make([]Note, 0, len(ids))
	for _, id := range ids {
		var n Note
		err := r.pool.QueryRow(ctx, `
			SELECT id, title FROM notes WHERE id = $1
		`, id).Scan(&n.ID, &n.Title)
		if err != nil {
			if err == pgx.ErrNoRows {
				continue
			}
			return nil, err
		}
		result = append(result, n)
	}
	return result, nil
}

// GetManyBatch — устранение N+1 одним запросом с ANY($1) (ПОСЛЕ)
func (r *NotesRepo) GetManyBatch(ctx context.Context, ids []int64) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title FROM notes WHERE id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Note, 0, len(ids))
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// SearchByTitle — полнотекстовый поиск (ускоряется GIN-индексом)
func (r *NotesRepo) SearchByTitle(ctx context.Context, query string) ([]Note, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title
		FROM notes
		WHERE to_tsvector('simple', title) @@ plainto_tsquery('simple', $1)
		LIMIT 100
	`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// CreateInTx — создание заметки в транзакции с уровнем ReadCommitted
func (r *NotesRepo) CreateInTx(ctx context.Context, title, content string) (Note, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback(ctx)

	var n Note
	err = tx.QueryRow(ctx, `
		INSERT INTO notes (title, content)
		VALUES ($1, $2)
		RETURNING id, title, content, created_at
	`, title, content).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	if err != nil {
		return Note{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Note{}, err
	}
	return n, nil
}
