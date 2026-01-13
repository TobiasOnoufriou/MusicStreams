package models

import "github.com/google/uuid"

type User struct {
	UserID   uuid.UUID `db:"id"`
	Email    string    `db:"email"`
	Username string    `db:"username"`
	AuthSub  string    `db:"auth_sub"`
}
