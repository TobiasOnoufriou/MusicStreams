package cmd

import (
	"music/src/auth"
	"music/src/database"
	"music/src/login"
	"music/src/music"
)

// Create a dependencies which initialises the service.
// When it intitialises the service then parse the database and stuff into it.

type Dependencies struct {
	music *music.Service
	login *login.Service
}

// Should have the database in here.
func NewDependencies(db *database.Database, auth *auth.Authenticator) *Dependencies {
	m := music.NewService(db)
	l := login.NewService(db, auth)

	return &Dependencies{
		music: m,
		login: l,
	}
}

func (d *Dependencies) GetMusic() *music.Service {
	return d.music
}

func (d *Dependencies) GetLogin() *login.Service {
	return d.login
}
