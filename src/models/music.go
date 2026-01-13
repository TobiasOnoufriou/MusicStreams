package models

import "github.com/google/uuid"

type Music struct {
	MusicID        uuid.UUID `db:"music_id"`
	UserID         uuid.UUID `db:"user_id"`
	MusicReference string    `db:"music_reference"`
}
