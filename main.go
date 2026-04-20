package main

import (
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/jackc/pgx/v5"
	db "github.com/jaisheel15/smart_notes_app_backend/db/generated"
	routes "github.com/jaisheel15/smart_notes_app_backend/handler"
	"github.com/jaisheel15/smart_notes_app_backend/service"
	"log"
	"net/http"
)

func main() {
	conn, err := pgx.Connect(
		context.Background(),
		"postgres://admin:iamhacker@localhost:5432/smart_notes_db",
	)

	if err != nil {
		panic(err)
	}

	defer conn.Close(context.Background())


	queries := db.New(conn)

	noteService := service.NewNoteService(queries)
	
	noteHandler := routes.NewNoteHandler(noteService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"http://localhost:3000"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
        AllowCredentials: true,
        MaxAge:           300,
    }))

	r.Get(
		"/notes",
		noteHandler.GetAllNotes,
	)

	r.Get(
		"/notes/{id}",
		noteHandler.GetNoteByID,
	)

	r.Post(
		"/notes",
		noteHandler.CreateNote,
	)

	r.Put(
		"/notes/{id}",
		noteHandler.UpdateNote,
	)

	r.Delete(
		"/notes/{id}",
		noteHandler.DeleteNote,
	)

	log.Println(
		"server on :8080",
	)

	http.ListenAndServe(
		":8080",
		r,
	)


}
