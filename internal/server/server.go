package server

import (
	"database/sql"
	"embed"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"amp/internal/handler"
)

func NewRouter(db *sql.DB, staticFiles embed.FS, templateFiles embed.FS) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	h := handler.New(db, templateFiles)

	r.Get("/", h.ServeIndex)

	fileServer := http.FileServer(http.FS(staticFiles))
	r.Handle("/static/*", fileServer)

	r.Route("/api", func(r chi.Router) {
		r.Get("/folders/browse", h.BrowseFolders)
		r.Post("/folders/select", h.SelectFolder)
		r.Get("/settings/last-folder", h.GetLastFolder)

		r.Get("/songs", h.ListSongs)
		r.Route("/songs/{id}", func(r chi.Router) {
			r.Get("/", h.GetSong)
			r.Delete("/", h.DeleteSong)
			r.Get("/stream", h.StreamSong)
			r.Get("/lyrics", h.GetLyrics)
			r.Delete("/lyrics", h.DeleteLyrics)
			r.Post("/lyrics/fetch", h.FetchLyrics)
			r.Put("/lyrics/approve", h.ApproveLyrics)
			r.Put("/lyrics/reject", h.RejectLyrics)
			r.Post("/lyrics/preview-url", h.PreviewLyricsURL)
			r.Post("/lyrics/import-url", h.ImportLyricsURL)
			r.Put("/lyrics", h.EditLyrics)
			r.Post("/tags", h.AddSongTag)
			r.Delete("/tags/{tagId}", h.RemoveSongTag)
		})

		r.Get("/tags", h.ListTags)
		r.Post("/tags", h.CreateTag)
		r.Delete("/tags/{id}", h.DeleteTag)
	})

	return r
}
