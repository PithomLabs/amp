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
		httpClient: &http.Client{Timeout: 5 * time.Minute},
	}
}

func (s *LyricsService) GetLyrics(ctx context.Context, songID int64) (*model.Lyrics, error) {
	return s.store.GetBySongID(ctx, songID)
}

type LRCResult struct {
	Plain    string
	Synced   string
	Duration float64
}

func (s *LyricsService) FetchLyrics(ctx context.Context, song *model.Song) (*model.Lyrics, error) {
	// Check cache first
	existing, err := s.store.GetBySongID(ctx, song.ID)
	if err == nil && existing != nil {
		return existing, nil
	}

	var result LRCResult
	var source string

	// 1. Try LRCLIB (primary)
	if song.Artist != "" && song.Title != "" {
		result, err = s.fetchFromLRCLIB(song.Artist, song.Title)
		if err == nil && (result.Plain != "" || result.Synced != "") {
			// Validate duration if we have one
			valid := true
			if song.Duration > 0 && result.Duration > 0 {
				diff := song.Duration - result.Duration
				if diff < 0 {
					diff = -diff
				}
				if diff > 15.0 {
					valid = false
				}
			}

			if valid {
				source = "lrclib"
			} else {
				// Mismatch, discard and try search
				result = LRCResult{}
			}
		}
	}

	// 2. Try LRCLIB fuzzy search
	if result.Plain == "" && result.Synced == "" {
		query := buildSearchQuery(song)
		if query != "" {
			result, err = s.searchLRCLIB(query, song.Duration)
			if err == nil && (result.Plain != "" || result.Synced != "") {
				source = "lrclib"
			}
		}
	}

	// 3. Fallback to Google scrape (plain only)
	if result.Plain == "" && result.Synced == "" {
		query := buildSearchQuery(song)
		if query != "" {
			var googleContent string
			googleContent, err = s.fetchFromGoogle(query)
			if err == nil && googleContent != "" {
				result.Plain = googleContent
				source = "google"
			}
		}
	}

	if result.Plain == "" && result.Synced == "" {
		return nil, fmt.Errorf("no lyrics found")
	}

	// If we only have synced, derive plain text from it by stripping timestamps
	if result.Plain == "" && result.Synced != "" {
		result.Plain = stripLRCTimestamps(result.Synced)
	}

	lyrics := &model.Lyrics{
		SongID:         song.ID,
		Content:        result.Plain,
		SyncedContent:  result.Synced,
		SourceDuration: result.Duration,
		Source:         source,
		Status:         "pending",
	}
	if err := s.store.Upsert(ctx, lyrics); err != nil {
		return nil, err
	}

	return s.store.GetBySongID(ctx, song.ID)
}

func stripLRCTimestamps(lrc string) string {
	var lines []string
	for _, line := range strings.Split(lrc, "\n") {
		// Remove [mm:ss.xx] prefixes
		clean := line
		for strings.HasPrefix(clean, "[") {
			idx := strings.Index(clean, "]")
			if idx == -1 {
				break
			}
			clean = clean[idx+1:]
		}
		lines = append(lines, clean)
	}
	return strings.Join(lines, "\n")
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

func (s *LyricsService) LookupSourceDuration(song *model.Song) float64 {
	if song.Artist != "" && song.Title != "" {
		result, err := s.fetchFromLRCLIB(song.Artist, song.Title)
		if err == nil && result.Duration > 0 {
			return result.Duration
		}
	}
	query := buildSearchQuery(song)
	if query != "" {
		result, err := s.searchLRCLIB(query, song.Duration)
		if err == nil && result.Duration > 0 {
			return result.Duration
		}
	}
	return 0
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
func (s *LyricsService) fetchFromLRCLIB(artist, title string) (LRCResult, error) {
	u := fmt.Sprintf("https://lrclib.net/api/get?artist_name=%s&track_name=%s",
		url.QueryEscape(artist), url.QueryEscape(title))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return LRCResult{}, err
	}
	req.Header.Set("User-Agent", "AMP/1.0 (https://github.com/amp)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return LRCResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return LRCResult{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return LRCResult{}, fmt.Errorf("lrclib status: %d", resp.StatusCode)
	}

	var result struct {
		PlainLyrics  string  `json:"plainLyrics"`
		SyncedLyrics string  `json:"syncedLyrics"`
		Duration     float64 `json:"duration"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return LRCResult{}, err
	}

	return LRCResult{Plain: result.PlainLyrics, Synced: result.SyncedLyrics, Duration: result.Duration}, nil
}

// LRCLIB fuzzy search
func (s *LyricsService) searchLRCLIB(query string, targetDuration float64) (LRCResult, error) {
	u := fmt.Sprintf("https://lrclib.net/api/search?q=%s", url.QueryEscape(query))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return LRCResult{}, err
	}
	req.Header.Set("User-Agent", "AMP/1.0 (https://github.com/amp)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return LRCResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return LRCResult{}, nil
	}

	var results []struct {
		PlainLyrics  string  `json:"plainLyrics"`
		SyncedLyrics string  `json:"syncedLyrics"`
		Duration     float64 `json:"duration"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return LRCResult{}, err
	}

	var best LRCResult
	var minDiff float64 = -1

	for _, r := range results {
		if r.PlainLyrics == "" && r.SyncedLyrics == "" {
			continue
		}

		// If no target duration, just take the first valid one
		if targetDuration == 0 {
			return LRCResult{Plain: r.PlainLyrics, Synced: r.SyncedLyrics, Duration: r.Duration}, nil
		}

		diff := r.Duration - targetDuration
		if diff < 0 {
			diff = -diff
		}

		// Tolerance: 15 seconds
		if diff <= 15.0 {
			if minDiff == -1 || diff < minDiff {
				minDiff = diff
				best = LRCResult{Plain: r.PlainLyrics, Synced: r.SyncedLyrics, Duration: r.Duration}
			}
		}
	}

	if minDiff != -1 {
		return best, nil
	}

	return LRCResult{}, nil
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

// fetchLRCLIBFromURL fetches and parses lyrics from a lrclib.net URL without saving.
func (s *LyricsService) fetchLRCLIBFromURL(ctx context.Context, rawURL string) (LRCResult, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host != "lrclib.net" {
		return LRCResult{}, fmt.Errorf("only lrclib.net URLs are supported")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return LRCResult{}, err
	}
	req.Header.Set("User-Agent", "AMP/1.0 (https://github.com/amp)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return LRCResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return LRCResult{}, fmt.Errorf("lrclib returned status %d", resp.StatusCode)
	}

	var result LRCResult
	if strings.HasPrefix(parsed.Path, "/api/search") {
		var results []struct {
			PlainLyrics  string  `json:"plainLyrics"`
			SyncedLyrics string  `json:"syncedLyrics"`
			Duration     float64 `json:"duration"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
			return LRCResult{}, err
		}
		for _, r := range results {
			if r.PlainLyrics != "" || r.SyncedLyrics != "" {
				result = LRCResult{Plain: r.PlainLyrics, Synced: r.SyncedLyrics, Duration: r.Duration}
				break
			}
		}
	} else {
		var single struct {
			PlainLyrics  string  `json:"plainLyrics"`
			SyncedLyrics string  `json:"syncedLyrics"`
			Duration     float64 `json:"duration"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&single); err != nil {
			return LRCResult{}, err
		}
		result = LRCResult{Plain: single.PlainLyrics, Synced: single.SyncedLyrics, Duration: single.Duration}
	}

	if result.Plain == "" && result.Synced != "" {
		result.Plain = stripLRCTimestamps(result.Synced)
	}
	if result.Plain == "" && result.Synced == "" {
		return LRCResult{}, fmt.Errorf("no lyrics found at URL")
	}

	return result, nil
}

func (s *LyricsService) PreviewFromURL(ctx context.Context, rawURL string) (LRCResult, error) {
	return s.fetchLRCLIBFromURL(ctx, rawURL)
}

func (s *LyricsService) ImportFromURL(ctx context.Context, songID int64, rawURL string) (*model.Lyrics, error) {
	result, err := s.fetchLRCLIBFromURL(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	lyrics := &model.Lyrics{
		SongID:         songID,
		Content:        result.Plain,
		SyncedContent:  result.Synced,
		SourceDuration: result.Duration,
		Source:         "lrclib-import",
		Status:         "pending",
	}
	if err := s.store.Upsert(ctx, lyrics); err != nil {
		return nil, err
	}

	return s.store.GetBySongID(ctx, songID)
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
