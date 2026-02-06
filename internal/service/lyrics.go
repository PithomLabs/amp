package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"

	"amp/internal/model"
	"amp/internal/store"
)

type LyricsService struct {
	store      *store.LyricsStore
	httpClient *http.Client
}

func NewLyricsService(store *store.LyricsStore) *LyricsService {
	return &LyricsService{
		store:      store,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *LyricsService) GetLyrics(ctx context.Context, songID int64) (*model.Lyrics, error) {
	return s.store.GetBySongID(ctx, songID)
}

func (s *LyricsService) FetchLyrics(ctx context.Context, song *model.Song) (*model.Lyrics, error) {
	// Check cache first
	existing, err := s.store.GetBySongID(ctx, song.ID)
	if err == nil && existing != nil {
		return existing, nil
	}

	var content, source string

	// 1. Try LRCLIB (primary)
	if song.Artist != "" && song.Title != "" {
		content, err = s.fetchFromLRCLIB(song.Artist, song.Title)
		if err == nil && content != "" {
			source = "lrclib"
		}
	}

	// 2. Try LRCLIB fuzzy search
	if content == "" {
		query := buildSearchQuery(song)
		if query != "" {
			content, err = s.searchLRCLIB(query)
			if err == nil && content != "" {
				source = "lrclib"
			}
		}
	}

	// 3. Fallback to Google scrape
	if content == "" {
		query := buildSearchQuery(song)
		if query != "" {
			content, err = s.fetchFromGoogle(query)
			if err == nil && content != "" {
				source = "google"
			}
		}
	}

	if content == "" {
		return nil, fmt.Errorf("no lyrics found")
	}

	lyrics := &model.Lyrics{
		SongID:  song.ID,
		Content: content,
		Source:  source,
		Status:  "pending",
	}
	if err := s.store.Upsert(ctx, lyrics); err != nil {
		return nil, err
	}

	return s.store.GetBySongID(ctx, song.ID)
}

func (s *LyricsService) ApproveLyrics(ctx context.Context, songID int64) error {
	return s.store.UpdateStatus(ctx, songID, "approved")
}

func (s *LyricsService) RejectLyrics(ctx context.Context, songID int64) error {
	return s.store.UpdateStatus(ctx, songID, "rejected")
}

func (s *LyricsService) EditLyrics(ctx context.Context, songID int64, content string) error {
	return s.store.UpdateContent(ctx, songID, content)
}

func buildSearchQuery(song *model.Song) string {
	parts := []string{}
	if song.Artist != "" {
		parts = append(parts, song.Artist)
	}
	if song.Title != "" {
		parts = append(parts, song.Title)
	}
	if len(parts) == 0 {
		name := strings.TrimSuffix(song.FileName, ".mp3")
		name = strings.TrimSuffix(name, ".MP3")
		parts = append(parts, name)
	}
	return strings.Join(parts, " ")
}

// LRCLIB exact match
func (s *LyricsService) fetchFromLRCLIB(artist, title string) (string, error) {
	u := fmt.Sprintf("https://lrclib.net/api/get?artist_name=%s&track_name=%s",
		url.QueryEscape(artist), url.QueryEscape(title))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AMP/1.0 (https://github.com/amp)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("lrclib status: %d", resp.StatusCode)
	}

	var result struct {
		PlainLyrics  string `json:"plainLyrics"`
		SyncedLyrics string `json:"syncedLyrics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.PlainLyrics != "" {
		return result.PlainLyrics, nil
	}
	return result.SyncedLyrics, nil
}

// LRCLIB fuzzy search
func (s *LyricsService) searchLRCLIB(query string) (string, error) {
	u := fmt.Sprintf("https://lrclib.net/api/search?q=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AMP/1.0 (https://github.com/amp)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", nil
	}

	var results []struct {
		PlainLyrics  string `json:"plainLyrics"`
		SyncedLyrics string `json:"syncedLyrics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return "", err
	}

	for _, r := range results {
		if r.PlainLyrics != "" {
			return r.PlainLyrics, nil
		}
		if r.SyncedLyrics != "" {
			return r.SyncedLyrics, nil
		}
	}
	return "", nil
}

// Google scrape fallback
func (s *LyricsService) fetchFromGoogle(query string) (string, error) {
	u := "https://www.google.com/search?q=" + url.QueryEscape(query+" lyrics")

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("google status: %d", resp.StatusCode)
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return "", err
	}

	return extractLyricsFromHTML(doc), nil
}

func extractLyricsFromHTML(n *html.Node) string {
	// Look for div elements that might contain lyrics
	// Google puts lyrics in divs with data-lyricid or specific class patterns
	var lyrics []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "div" {
			for _, a := range n.Attr {
				if a.Key == "data-lyricid" || (a.Key == "class" && strings.Contains(a.Val, "lyrics")) {
					text := extractText(n)
					if len(text) > 50 {
						lyrics = append(lyrics, text)
					}
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)

	if len(lyrics) > 0 {
		// Return the longest match (most likely the full lyrics)
		longest := lyrics[0]
		for _, l := range lyrics[1:] {
			if len(l) > len(longest) {
				longest = l
			}
		}
		return longest
	}
	return ""
}

func extractText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && (n.Data == "br" || n.Data == "div" || n.Data == "p") {
			sb.WriteString("\n")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(sb.String())
}
