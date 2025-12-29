package models

import uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"

type User struct {
	UserID uuid.UUID `sql:`
}
