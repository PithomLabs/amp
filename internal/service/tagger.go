package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"amp/internal/model"
	"amp/internal/store"
)

var featSplitter = regexp.MustCompile(`(?i)\s+(?:feat\.?|ft\.?|featuring)\s+`)

type Tagger struct {
	tags *store.TagStore
}

func NewTagger(tags *store.TagStore) *Tagger {
	return &Tagger{tags: tags}
}

func (t *Tagger) AutoTagSong(ctx context.Context, songID int64, song *model.Song) error {
	// Artist tags
	if song.Artist != "" {
		artists := featSplitter.Split(song.Artist, -1)
		for _, artist := range artists {
			artist = strings.TrimSpace(artist)
			if artist == "" {
				continue
			}
			tagID, err := t.tags.GetOrCreate(ctx, artist, "artist")
			if err != nil {
				return fmt.Errorf("create artist tag %q: %w", artist, err)
			}
			if err := t.tags.AddSongTag(ctx, songID, tagID, "auto"); err != nil {
				return err
			}
		}
	}

	// Genre tag
	if song.Genre != "" {
		genre := normalizeGenre(song.Genre)
		tagID, err := t.tags.GetOrCreate(ctx, genre, "genre")
		if err != nil {
			return fmt.Errorf("create genre tag %q: %w", genre, err)
		}
		if err := t.tags.AddSongTag(ctx, songID, tagID, "auto"); err != nil {
			return err
		}
	}

	// Decade tag
	if song.Year > 0 {
		decade := (song.Year / 10) * 10
		label := fmt.Sprintf("%ds", decade)
		tagID, err := t.tags.GetOrCreate(ctx, label, "decade")
		if err != nil {
			return fmt.Errorf("create decade tag %q: %w", label, err)
		}
		if err := t.tags.AddSongTag(ctx, songID, tagID, "auto"); err != nil {
			return err
		}
	}

	return nil
}

func normalizeGenre(genre string) string {
	g := strings.TrimSpace(genre)
	lower := strings.ToLower(g)

	synonyms := map[string]string{
		"hip hop":          "Hip-Hop",
		"hip-hop":          "Hip-Hop",
		"hiphop":           "Hip-Hop",
		"r&b":              "R&B",
		"rnb":              "R&B",
		"rhythm and blues": "R&B",
		"rock & roll":      "Rock",
		"rock and roll":    "Rock",
		"pop/rock":         "Pop Rock",
		"alt rock":         "Alternative Rock",
		"alt. rock":        "Alternative Rock",
		"electronica":      "Electronic",
		"edm":              "Electronic",
	}

	if normalized, ok := synonyms[lower]; ok {
		return normalized
	}
	// Title-case first letter
	if len(g) > 0 {
		return strings.ToUpper(g[:1]) + g[1:]
	}
	return g
}
