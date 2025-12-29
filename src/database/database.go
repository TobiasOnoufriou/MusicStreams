package database

import (
	"fmt"
	"music/src/database/sql"
	"music/src/models"

	"github.com/jackc/pgx"
)

type Database struct {
	config     *sql.Config
	Connection *pgx.Conn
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

func (d *Database) Connect() *pgx.Conn {
	// pgUrl := "postgres://test:password@localhost:5432/database_name"

	conf := pgx.ConnConfig{
		User:     d.config.Name,
		Password: d.config.Password,
		Host:     d.config.Host,
		Port:     d.config.Port,
	}
	conn, err := pgx.Connect(conf)
	if err != nil {
		// TODO: Add error handling.
		fmt.Errorf("fuck bro we cant connect!", err)
		return nil
	}

	return conn
}
