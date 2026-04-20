package routes

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jaisheel15/smart_notes_app_backend/service"
)

type NoteHandler struct {
	Service *service.NoteService
}

func NewNoteHandler(s *service.NoteService) *NoteHandler {
	return &NoteHandler{
		Service: s,
	}
}

type CreateNoteRequest struct {
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
}

type UpdateNoteRequest struct {
	Title   string          `json:"title"`
	Content json.RawMessage `json:"content"`
}

func (h *NoteHandler) GetAllNotes(
	w http.ResponseWriter,
	r *http.Request,
) {

	notes, err := h.Service.GetAllNotes(
		r.Context(),
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(notes)
}

func (h *NoteHandler) GetNoteByID(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r,"id")

	var uuidID pgtype.UUID

	if err := uuidID.Scan(id); err != nil {
		http.Error(w,"invalid id",400)
		return
	}

	note, err := h.Service.GetNoteByID(
		r.Context(),
		uuidID,
	)

	if err != nil {
		http.Error(w,err.Error(),404)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(note)
}

func (h *NoteHandler) CreateNote(
	w http.ResponseWriter,
	r *http.Request,
) {

	var req CreateNoteRequest

	err := json.NewDecoder(
		r.Body,
	).Decode(&req)

	if err != nil {
		http.Error(w,"invalid json",400)
		return
	}

	if req.Title == "" {
		http.Error(w,"title required",400)
		return
	}

	note, err := h.Service.CreateNote(
		r.Context(),
		req.Title,
		req.Content,
	)

	if err != nil {
		http.Error(w,err.Error(),500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusCreated,
	)

	json.NewEncoder(w).Encode(note)
}

func (h *NoteHandler) UpdateNote(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r,"id")

	var uuidID pgtype.UUID

	if err := uuidID.Scan(id); err != nil {
		http.Error(w,"invalid id",400)
		return
	}

	var req UpdateNoteRequest

	err := json.NewDecoder(
		r.Body,
	).Decode(&req)

	if err != nil {
		http.Error(w,"invalid json",400)
		return
	}

	note, err := h.Service.UpdateNote(
		r.Context(),
		uuidID,
		req.Title,
		req.Content,
	)

	if err != nil {
		http.Error(w,err.Error(),500)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(note)
}

func (h *NoteHandler) DeleteNote(
	w http.ResponseWriter,
	r *http.Request,
) {

	id := chi.URLParam(r,"id")

	var uuidID pgtype.UUID

	if err := uuidID.Scan(id); err != nil {
		http.Error(w,"invalid id",400)
		return
	}

	err := h.Service.DeleteNote(
		r.Context(),
		uuidID,
	)

	if err != nil {
		http.Error(w,err.Error(),500)
		return
	}

	w.WriteHeader(
		http.StatusNoContent,
	)
}