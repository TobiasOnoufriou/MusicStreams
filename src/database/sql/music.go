package sql

import (
	"music/src/models"
)

func (s *Datastore) GetMusic() *models.Music {
	s.Conn.Exec("SELECT")
	return nil
}

func (s *Datastore) InsertMusic(m *models.Music) {
	// TODO: For now just do the atomic insert then move to a Transactional Insert within refactor when all is working
	_, err := s.Conn.Exec("INSERT into music_directory(user_id, music_reference) VALUES ($1, $2)", m.UserID, m.MusicReference)
	if err != nil {
		return
	}
}
