package store

import (
	"context"
	"database/sql"
	"strings"

	"amp/internal/model"
)

type SongStore struct {
	db *sql.DB
}

func NewSongStore(db *sql.DB) *SongStore {
	return &SongStore{db: db}
}

func (s *SongStore) UpsertSong(ctx context.Context, song *model.Song) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO songs (file_path, file_name, title, artist, album, genre, year, duration)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			file_name = excluded.file_name,
			title     = excluded.title,
			artist    = excluded.artist,
			album     = excluded.album,
			genre     = excluded.genre,
			year      = excluded.year,
			duration  = CASE WHEN excluded.duration > 0 THEN excluded.duration ELSE songs.duration END
	`, song.FilePath, song.FileName, song.Title, song.Artist, song.Album, song.Genre, song.Year, song.Duration)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if id == 0 {
		err = s.db.QueryRowContext(ctx, "SELECT id FROM songs WHERE file_path = ?", song.FilePath).Scan(&id)
	}
	return id, err
}

func (s *SongStore) ListSongs(ctx context.Context) ([]model.Song, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id, s.file_path, s.file_name, s.title, s.artist, s.album, s.genre, s.year, s.duration, s.created_at,
		       COALESCE(l.status, '')
		FROM songs s
		LEFT JOIN lyrics l ON s.id = l.song_id
		ORDER BY s.file_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var songs []model.Song
	for rows.Next() {
		var song model.Song
		if err := rows.Scan(&song.ID, &song.FilePath, &song.FileName, &song.Title, &song.Artist,
			&song.Album, &song.Genre, &song.Year, &song.Duration, &song.CreatedAt, &song.LyricsStatus); err != nil {
			return nil, err
		}
		songs = append(songs, song)
	}
	return songs, rows.Err()
}

func (s *SongStore) ListSongsByTags(ctx context.Context, tagIDs []int64) ([]model.Song, error) {
	if len(tagIDs) == 0 {
		return s.ListSongs(ctx)
	}

	placeholders := strings.Repeat("?,", len(tagIDs)-1) + "?"
	args := make([]interface{}, len(tagIDs))
	for i, id := range tagIDs {
		args[i] = id
	}

	query := `
		SELECT DISTINCT s.id, s.file_path, s.file_name, s.title, s.artist, s.album, s.genre, s.year, s.duration, s.created_at,
		       COALESCE(l.status, '')
		FROM songs s
		LEFT JOIN lyrics l ON s.id = l.song_id
		JOIN song_tags st ON s.id = st.song_id
		WHERE st.tag_id IN (` + placeholders + `)
		ORDER BY s.file_name
	`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var songs []model.Song
	for rows.Next() {
		var song model.Song
		if err := rows.Scan(&song.ID, &song.FilePath, &song.FileName, &song.Title, &song.Artist,
			&song.Album, &song.Genre, &song.Year, &song.Duration, &song.CreatedAt, &song.LyricsStatus); err != nil {
			return nil, err
		}
		songs = append(songs, song)
	}
	return songs, rows.Err()
}

func (s *SongStore) GetSong(ctx context.Context, id int64) (*model.Song, error) {
	var song model.Song
	err := s.db.QueryRowContext(ctx, `
		SELECT id, file_path, file_name, title, artist, album, genre, year, duration, created_at
		FROM songs WHERE id = ?
	`, id).Scan(&song.ID, &song.FilePath, &song.FileName, &song.Title, &song.Artist,
		&song.Album, &song.Genre, &song.Year, &song.Duration, &song.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &song, nil
}

func (s *SongStore) DeleteSongsNotInPaths(ctx context.Context, folderPath string, paths []string) error {
	if len(paths) == 0 {
		_, err := s.db.ExecContext(ctx,
			"DELETE FROM songs WHERE file_path LIKE ?",
			folderPath+"/%")
		return err
	}

	placeholders := strings.Repeat("?,", len(paths)-1) + "?"
	args := make([]interface{}, 0, len(paths)+1)
	args = append(args, folderPath+"/%")
	for _, p := range paths {
		args = append(args, p)
	}

	_, err := s.db.ExecContext(ctx,
		"DELETE FROM songs WHERE file_path LIKE ? AND file_path NOT IN ("+placeholders+")",
		args...)
	return err
}

func (s *SongStore) DeleteSong(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM songs WHERE id = ?", id)
	return err
}

func (s *SongStore) UpdateDuration(ctx context.Context, id int64, duration float64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE songs SET duration = ? WHERE id = ?", duration, id)
	return err
}
