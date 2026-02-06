package handler

import (
	"database/sql"
	"embed"
	"html/template"
	"net/http"

	"amp/internal/service"
	"amp/internal/store"
)

type Handler struct {
	db            *sql.DB
	templateFiles embed.FS
	songStore     *store.SongStore
	lyricsStore   *store.LyricsStore
	tagStore      *store.TagStore
	settingsStore *store.SettingsStore
	scanner       *service.Scanner
	lyricsSvc     *service.LyricsService
}

func New(db *sql.DB, templateFiles embed.FS) *Handler {
	ss := store.NewSongStore(db)
	ls := store.NewLyricsStore(db)
	ts := store.NewTagStore(db)
	sets := store.NewSettingsStore(db)
	tagger := service.NewTagger(ts)
	scanner := service.NewScanner(ss, tagger)
	lyricsSvc := service.NewLyricsService(ls)
	return &Handler{
		db:            db,
		templateFiles: templateFiles,
		songStore:     ss,
		lyricsStore:   ls,
		tagStore:      ts,
		settingsStore: sets,
		scanner:       scanner,
		lyricsSvc:     lyricsSvc,
	}
}

func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(h.templateFiles, "templates/index.html")
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
