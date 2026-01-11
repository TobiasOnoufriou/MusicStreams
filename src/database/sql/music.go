package sql

import (
	"music/src/models"
)

func (s *Datastore) GetMusic() *models.Music {
	s.Conn.Exec("SELECT")
	return nil
}

func (s *Datastore) InsertMusic(m *models.Music) {
	//query := `INSERT INTO Music(MusicID,  )`

	// TODO: For now just do the atomic insert then move to a Transactional Insert within refactor when all is working
	s.Conn.Exec("INSERT")
}
