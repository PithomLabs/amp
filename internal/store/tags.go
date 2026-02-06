package store

import (
	"context"
	"database/sql"

	"amp/internal/model"
)

type TagStore struct {
	db *sql.DB
}

func NewTagStore(db *sql.DB) *TagStore {
	return &TagStore{db: db}
}

func (s *TagStore) GetOrCreate(ctx context.Context, name, category string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, "SELECT id FROM tags WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, "INSERT INTO tags (name, category) VALUES (?, ?)", name, category)
	if err != nil {
		// Race condition: another goroutine inserted it
		err2 := s.db.QueryRowContext(ctx, "SELECT id FROM tags WHERE name = ?", name).Scan(&id)
		if err2 == nil {
			return id, nil
		}
		return 0, err
	}
	return res.LastInsertId()
}

func (s *TagStore) ListWithCounts(ctx context.Context) ([]model.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.category, COUNT(st.song_id) as count
		FROM tags t
		LEFT JOIN song_tags st ON t.id = st.tag_id
		GROUP BY t.id
		ORDER BY t.category, t.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Count); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (s *TagStore) AddSongTag(ctx context.Context, songID, tagID int64, source string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT OR IGNORE INTO song_tags (song_id, tag_id, source) VALUES (?, ?, ?)",
		songID, tagID, source)
	return err
}

func (s *TagStore) RemoveSongTag(ctx context.Context, songID, tagID int64) error {
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM song_tags WHERE song_id = ? AND tag_id = ?", songID, tagID)
	return err
}

func (s *TagStore) DeleteTag(ctx context.Context, tagID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM tags WHERE id = ?", tagID)
	return err
}

func (s *TagStore) GetSongTags(ctx context.Context, songID int64) ([]model.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.category, st.source
		FROM tags t
		JOIN song_tags st ON t.id = st.tag_id
		WHERE st.song_id = ?
		ORDER BY t.category, t.name
	`, songID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var t model.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.Source); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}
