package store

import (
	"context"
	"database/sql"

	"amp/internal/model"
)

type LyricsStore struct {
	db *sql.DB
}

func NewLyricsStore(db *sql.DB) *LyricsStore {
	return &LyricsStore{db: db}
}

func (s *LyricsStore) GetBySongID(ctx context.Context, songID int64) (*model.Lyrics, error) {
	var l model.Lyrics
	err := s.db.QueryRowContext(ctx, `
		SELECT id, song_id, content, COALESCE(synced_content, ''), COALESCE(source_duration, 0), source, status, fetched_at, reviewed_at
		FROM lyrics WHERE song_id = ?
	`, songID).Scan(&l.ID, &l.SongID, &l.Content, &l.SyncedContent, &l.SourceDuration, &l.Source, &l.Status, &l.FetchedAt, &l.ReviewedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *LyricsStore) Upsert(ctx context.Context, l *model.Lyrics) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO lyrics (song_id, content, synced_content, source_duration, source, status)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(song_id) DO UPDATE SET
			content         = excluded.content,
			synced_content  = excluded.synced_content,
			source_duration = excluded.source_duration,
			source          = excluded.source,
			status          = 'pending',
			fetched_at      = CURRENT_TIMESTAMP,
			reviewed_at     = NULL
	`, l.SongID, l.Content, l.SyncedContent, l.SourceDuration, l.Source, l.Status)
	return err
}

func (s *LyricsStore) UpdateStatus(ctx context.Context, songID int64, status string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE lyrics SET status = ?, reviewed_at = CURRENT_TIMESTAMP WHERE song_id = ?",
		status, songID)
	return err
}

func (s *LyricsStore) UpdateContent(ctx context.Context, songID int64, content string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE lyrics SET content = ?, status = 'approved', reviewed_at = CURRENT_TIMESTAMP WHERE song_id = ?",
		content, songID)
	return err
}

func (s *LyricsStore) UpdateSourceDuration(ctx context.Context, songID int64, duration float64) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE lyrics SET source_duration = ? WHERE song_id = ?",
		duration, songID)
	return err
}

func (s *LyricsStore) DeleteBySongID(ctx context.Context, songID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM lyrics WHERE song_id = ?", songID)
	return err
}
