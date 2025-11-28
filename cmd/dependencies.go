package cmd

import (
	"music/src/database"
	"music/src/music"
)

// Create a dependencies which initialises the service.
// When it intitialises the service then parse the database and stuff into it.

type Dependencies struct {
	music *music.Service
}

// Should have the database in here.
func NewDependencies(db *database.Database) *Dependencies {
	m := music.NewService(db)

	return &Dependencies{
		music: m,
	}
}

func (d *Dependencies) GetMusic() *music.Service {
	return d.music
}
