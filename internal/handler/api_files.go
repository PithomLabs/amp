package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ListSongs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	tagParam := r.URL.Query().Get("tags")
	if tagParam != "" {
		parts := strings.Split(tagParam, ",")
		var tagIDs []int64
		for _, p := range parts {
			id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
			if err == nil {
				tagIDs = append(tagIDs, id)
			}
		}
		if len(tagIDs) > 0 {
			songs, err := h.songStore.ListSongsByTags(ctx, tagIDs)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			// Attach tags to each song
			for i := range songs {
				tags, _ := h.tagStore.GetSongTags(ctx, songs[i].ID)
				songs[i].Tags = tags
			}
			writeJSON(w, http.StatusOK, songs)
			return
		}
	}

	songs, err := h.songStore.ListSongs(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	// Attach tags to each song
	for i := range songs {
		tags, _ := h.tagStore.GetSongTags(ctx, songs[i].ID)
		songs[i].Tags = tags
	}
	writeJSON(w, http.StatusOK, songs)
}

func (h *Handler) DeleteSong(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	if err := h.songStore.DeleteSong(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) GetSong(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	song, err := h.songStore.GetSong(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "song not found"})
		return
	}

	tags, _ := h.tagStore.GetSongTags(r.Context(), song.ID)
	song.Tags = tags

	writeJSON(w, http.StatusOK, song)
}
