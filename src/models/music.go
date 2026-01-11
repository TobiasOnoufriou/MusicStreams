package models

import uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"

type Music struct {
	MusicID        uuid.UUID `db:"music_id"`
	UserID         uuid.UUID `db:"user_id"`
	MusicReference string    `db:"music_reference"`
}
