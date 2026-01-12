package sql

import (
	"errors"
	"music/src/models"

	"github.com/jackc/pgx"
	uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"
)

func (s *Datastore) GetMusicByUserID(userID uuid.UUID) []*models.Music {
	var music []*models.Music
	rows, err := s.Conn.Query(`SELECT music_id, user_id, music_reference FROM music_directory WHERE user_id = $1`, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var m models.Music
		err := rows.Scan(
			&m.MusicID,
			&m.MusicReference,
			&m.UserID,
		)
		if err != nil {
			return nil
		}
		music = append(music, &m)
	}

	return music
}

func (s *Datastore) GetMusicByReference(reference string) *models.Music {
	var m *models.Music
	err := s.Conn.QueryRow(`SELECT music_id, user_id, music_reference FROM music_directory WHERE music_reference = $1`, reference).Scan(&m.MusicID, &m.UserID, &m.MusicReference)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	return m
}

func (s *Datastore) InsertMusic(m *models.Music) {
	// TODO: For now just do the atomic insert then move to a Transactional Insert within refactor when all is working
	_, err := s.Conn.Exec("INSERT into music_directory(user_id, music_reference) VALUES ($1, $2)", m.UserID, m.MusicReference)
	if err != nil {
		return
	}
}
