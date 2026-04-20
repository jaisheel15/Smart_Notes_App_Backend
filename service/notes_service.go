package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/jaisheel15/smart_notes_app_backend/db/generated"
)

type NoteService struct {
	queries *db.Queries
}

func NewNoteService(
	q *db.Queries,
) *NoteService {

	return &NoteService{
		queries: q,
	}
}

func (s *NoteService) GetAllNotes(
	ctx context.Context,
) ([]db.Note, error) {

	return s.queries.ListNotes(ctx)
}

func (s *NoteService) GetNoteByID(
	ctx context.Context,
	id pgtype.UUID,
) (db.Note, error) {

	return s.queries.GetNoteByID(
		ctx,
		id,
	)
}

func (s *NoteService) CreateNote(
	ctx context.Context,
	title string,
	content []byte,
) (db.Note, error) {

	return s.queries.CreateNote(
		ctx,
		db.CreateNoteParams{
			Title: title,
			Content: content,
		},
	)
}

func (s *NoteService) UpdateNote(
	ctx context.Context,
	id pgtype.UUID,
	title string,
	content []byte,
) (db.Note, error) {

	return s.queries.UpdateNote(
		ctx,
		db.UpdateNoteParams{
			ID: id,
			Title: title,
			Content: content,
		},
	)
}

func (s *NoteService) DeleteNote(
	ctx context.Context,
	id pgtype.UUID,
) error {

	return s.queries.DeleteNote(
		ctx,
		id,
	)
}