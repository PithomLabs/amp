package handler

import (
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) StreamSong(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	song, err := h.songStore.GetSong(r.Context(), id)
	if err != nil {
		http.Error(w, "song not found", http.StatusNotFound)
		return
	}

	file, err := os.Open(song.FilePath)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "file stat error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	http.ServeContent(w, r, song.FileName, stat.ModTime(), file)
}
