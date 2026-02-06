package model

import "time"

type Song struct {
	ID           int64     `json:"id"`
	FilePath     string    `json:"filePath"`
	FileName     string    `json:"fileName"`
	Title        string    `json:"title"`
	Artist       string    `json:"artist"`
	Album        string    `json:"album"`
	Genre        string    `json:"genre"`
	Year         int       `json:"year"`
	Duration     float64   `json:"duration"`
	CreatedAt    time.Time `json:"createdAt"`
	Tags         []Tag     `json:"tags,omitempty"`
	LyricsStatus string    `json:"lyricsStatus,omitempty"`
}

type Lyrics struct {
	ID            int64      `json:"id"`
	SongID        int64      `json:"songId"`
	Content       string     `json:"content"`
	SyncedContent  string     `json:"syncedContent,omitempty"`
	SourceDuration float64   `json:"sourceDuration,omitempty"`
	Source         string    `json:"source"`
	Status        string     `json:"status"`
	FetchedAt     time.Time  `json:"fetchedAt"`
	ReviewedAt    *time.Time `json:"reviewedAt,omitempty"`
}

type Tag struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Count    int    `json:"count,omitempty"`
	Source   string `json:"source,omitempty"`
}

type FolderEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
}
