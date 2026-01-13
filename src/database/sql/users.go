package sql

import (
	"errors"
	"music/src/models"

	"github.com/jackc/pgx"
)

func (s *Datastore) InsertUser(u *models.User) {
	_, err := s.Conn.Exec("INSERT INTO users(username, email, auth_sub) VALUES ($1, $2, $3)", u.Username, u.Email, u.AuthSub)
	if err != nil {
		return
	}
}

func (s *Datastore) GetUserByEmail(email string) *models.User {
	var u models.User
	err := s.Conn.QueryRow(`SELECT id, username, email FROM users WHERE email = $1`, email).Scan(&u.UserID, &u.Username, &u.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	return &u
}

func (s *Datastore) GetUserByAuthID(userID string) *models.User {
	var u models.User
	err := s.Conn.QueryRow(`SELECT id, username, email, auth_sub FROM users WHERE auth_sub = $1`, userID).Scan(&u.UserID, &u.Username, &u.Email, &u.AuthSub)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	return &u
}
