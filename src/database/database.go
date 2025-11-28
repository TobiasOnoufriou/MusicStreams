package database

import (
	"music/src/database/sql"
	"music/src/models"
)

type Database struct {
	config *sql.Config
	DataAccess
}

type DataAccess interface {
	GetMusic() *models.Music
}

type Transaction interface {
	InsertMusic(*models.Music)
	DataAccess
}

func NewDatabase(c *sql.Config) *Database {
	return &Database{
		config: c,
	}
}

func (d *Database) Connect() {
	// pgUrl := "postgres://test:password@localhost:5432/database_name"

	// conf := &pgx.ConnConfig{
	// 	Port: ,
	// }
	// conn, err := pgx.Connect(context.Background(), pgUrl)
}
