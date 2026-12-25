package service

import (
	"context"
	"errors"

	"practice-16/internal/models"
	"practice-16/internal/repo"
)

var ErrInvalidInput = errors.New("title and content are required")

type Service struct {
	Notes repo.NoteRepo
}

func (s Service) Create(ctx context.Context, n *models.Note) error {
	if n.Title == "" || n.Content == "" {
		return ErrInvalidInput
	}
	return s.Notes.Create(ctx, n)
}

func (s Service) Get(ctx context.Context, id int64) (models.Note, error) {
	return s.Notes.Get(ctx, id)
}

func (s Service) List(ctx context.Context) ([]models.Note, error) {
	return s.Notes.List(ctx)
}

func (s Service) Update(ctx context.Context, id int64, in models.NoteUpdateInput) (models.Note, error) {
	return s.Notes.Update(ctx, id, in)
}

func (s Service) Delete(ctx context.Context, id int64) error {
	return s.Notes.Delete(ctx, id)
}
