package service

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dhowden/tag"

	"amp/internal/model"
	"amp/internal/store"
)

var trackNumRegex = regexp.MustCompile(`^\d{1,3}[\.\-\s]+`)

type Scanner struct {
	songs  *store.SongStore
	tagger *Tagger
}

func NewScanner(songs *store.SongStore, tagger *Tagger) *Scanner {
	return &Scanner{songs: songs, tagger: tagger}
}

type ScanResult struct {
	SongCount int `json:"songCount"`
	TagCount  int `json:"tagCount"`
}

func (s *Scanner) ScanFolder(ctx context.Context, folderPath string) (*ScanResult, error) {
	var paths []string
	var songs []*model.Song

	err := filepath.WalkDir(folderPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible dirs
		}
		if d.IsDir() {
			return nil
		}
		// Skip symlinks
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".mp3") {
			return nil
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			absPath = path
		}
		paths = append(paths, absPath)

		song := extractMetadata(absPath, d.Name())
		songs = append(songs, song)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk dir: %w", err)
	}

	// Upsert all songs
	songIDs := make([]int64, 0, len(songs))
	for _, song := range songs {
		id, err := s.songs.UpsertSong(ctx, song)
		if err != nil {
			log.Printf("upsert song %s: %v", song.FileName, err)
			continue
		}
		song.ID = id
		songIDs = append(songIDs, id)
	}

	// Cleanup removed files
	if err := s.songs.DeleteSongsNotInPaths(ctx, folderPath, paths); err != nil {
		log.Printf("cleanup stale songs: %v", err)
	}

	// Auto-tag
	tagCount := 0
	for _, song := range songs {
		if song.ID == 0 {
			continue
		}
		if err := s.tagger.AutoTagSong(ctx, song.ID, song); err != nil {
			log.Printf("auto-tag %s: %v", song.FileName, err)
		} else {
			tagCount++
		}
	}

	return &ScanResult{SongCount: len(songIDs), TagCount: tagCount}, nil
}

func extractMetadata(absPath, fileName string) *model.Song {
	song := &model.Song{
		FilePath: absPath,
		FileName: fileName,
	}

	// Try ID3 tags
	f, err := os.Open(absPath)
	if err != nil {
		parseFileName(song)
		return song
	}
	defer f.Close()

	m, err := readTagSafe(f)
	if err != nil || m == nil {
		parseFileName(song)
		return song
	}

	song.Title = strings.TrimSpace(m.Title())
	song.Artist = strings.TrimSpace(m.Artist())
	song.Album = strings.TrimSpace(m.Album())
	song.Genre = strings.TrimSpace(m.Genre())
	song.Year = m.Year()

	// Fallback to filename if ID3 has no title
	if song.Title == "" {
		parseFileName(song)
	}

	return song
}

func readTagSafe(f *os.File) (m tag.Metadata, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tag panic: %v", r)
		}
	}()
	m, err = tag.ReadFrom(f)
	return
}

func parseFileName(song *model.Song) {
	name := strings.TrimSuffix(song.FileName, ".mp3")
	name = strings.TrimSuffix(name, ".MP3")
	name = strings.TrimSuffix(name, ".Mp3")
	name = trackNumRegex.ReplaceAllString(name, "")
	name = strings.TrimSpace(name)

	// Try "Artist - Title" pattern
	if parts := strings.SplitN(name, " - ", 2); len(parts) == 2 {
		if song.Artist == "" {
			song.Artist = strings.TrimSpace(parts[0])
		}
		if song.Title == "" {
			song.Title = strings.TrimSpace(parts[1])
		}
	} else if song.Title == "" {
		song.Title = name
	}
}
