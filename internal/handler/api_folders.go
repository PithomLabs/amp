package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"amp/internal/model"
)

func (h *Handler) BrowseFolders(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			path = "/"
		} else {
			path = home
		}
	}

	// Resolve to absolute and clean
	absPath, err := filepath.Abs(path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid path"})
		return
	}

	entries, err := os.ReadDir(absPath)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cannot read directory"})
		return
	}

	var folders []model.FolderEntry
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue // skip hidden dirs
		}
		folders = append(folders, model.FolderEntry{
			Name: name,
			Path: filepath.Join(absPath, name),
		})
	}

	sort.Slice(folders, func(i, j int) bool {
		return strings.ToLower(folders[i].Name) < strings.ToLower(folders[j].Name)
	})

	writeJSON(w, http.StatusOK, folders)
}

func (h *Handler) SelectFolder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	absPath, err := filepath.Abs(body.Path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid path"})
		return
	}

	info, err := os.Stat(absPath)
	if err != nil || !info.IsDir() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not a directory"})
		return
	}

	result, err := h.scanner.ScanFolder(r.Context(), absPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Save last selected folder
	h.settingsStore.Set(r.Context(), "last_folder", absPath)

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) GetLastFolder(w http.ResponseWriter, r *http.Request) {
	val, err := h.settingsStore.Get(r.Context(), "last_folder")
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no saved folder"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": val})
}
