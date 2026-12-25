package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"practice-16/internal/models"
)

var ErrNotFound = errors.New("not found")

type NoteRepo struct {
	DB *sql.DB
}

func (r NoteRepo) Create(ctx context.Context, n *models.Note) error {
	return r.DB.QueryRowContext(ctx,
		`INSERT INTO notes (title, content)
		 VALUES ($1, $2)
		 RETURNING id, created_at, updated_at`,
		n.Title, n.Content,
	).Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
}

func (r NoteRepo) Get(ctx context.Context, id int64) (models.Note, error) {
	var n models.Note
	err := r.DB.QueryRowContext(ctx,
		`SELECT id, title, content, created_at, updated_at
		 FROM notes WHERE id = $1`,
		id,
	).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r NoteRepo) List(ctx context.Context) ([]models.Note, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT id, title, content, created_at, updated_at
		 FROM notes ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Note
	for rows.Next() {
		var n models.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r NoteRepo) Update(ctx context.Context, id int64, in models.NoteUpdateInput) (models.Note, error) {
	sets := make([]string, 0, 2)
	args := make([]any, 0, 3)
	idx := 1

	if in.Title != nil {
		sets = append(sets, "title = $"+itoa(idx))
		args = append(args, *in.Title)
		idx++
	}
	if in.Content != nil {
		sets = append(sets, "content = $"+itoa(idx))
		args = append(args, *in.Content)
		idx++
	}
	if len(sets) == 0 {
		return r.Get(ctx, id)
	}

	args = append(args, id)
	query := `UPDATE notes SET ` + strings.Join(sets, ", ") +
		` WHERE id = $` + itoa(idx) +
		` RETURNING id, title, content, created_at, updated_at`

	var n models.Note
	err := r.DB.QueryRowContext(ctx, query, args...).
		Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Note{}, ErrNotFound
	}
	return n, err
}

func (r NoteRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func itoa(n int) string {
	const digits = "0123456789"
	if n < 10 {
		return string(digits[n])
	}
	return itoa(n/10) + string(digits[n%10])
}
