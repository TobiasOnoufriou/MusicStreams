package sql

import "music/src/models"

func (s *Datastore) InsertUser(u *models.User) {
	_, err := s.Conn.Exec("INSERT INTO users(username, email) VALUES ($1, $2)", u.Username, u.Email)
	if err != nil {
		return
	}
}

func (s *Datastore) GetUserByEmail(email string) *models.User {
	return nil
}
