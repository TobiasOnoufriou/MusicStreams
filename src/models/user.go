package models

import uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"

type User struct {
	UserID   uuid.UUID `db:"id"`
	Email    string    `db:"email"`
	Username string    `db:"username"`
	AuthSub  string    `db:"auth_sub"`
}
