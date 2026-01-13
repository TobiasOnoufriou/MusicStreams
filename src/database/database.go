package database

import (
	"fmt"
	"music/src/database/sql"
	"music/src/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx"
)

type Database struct {
	config *sql.Config
	Transaction
}

type DataAccess interface {
	GetMusicByUserID(userID uuid.UUID) []*models.Music
	GetMusicByMusicID(reference uuid.UUID) *models.Music
	GetUserByEmail(email string) *models.User
	GetUserByAuthID(userID string) *models.User
}

type Transaction interface {
	InsertMusic(m *models.Music)
	InsertUser(u *models.User)
	DataAccess
}

func NewDatabase(c *sql.Config) *Database {
	// TODO: Make better currently doesn't actually do any transactional stuff.
	conf := pgx.ConnConfig{
		User:     c.Username,
		Database: c.Name,
		Password: c.Password,
		Host:     c.Host,
		Port:     c.Port,
	}

	conn, err := pgx.Connect(conf)
	if err != nil {
		fmt.Errorf("Cannot connect to databse %v", err)
		return nil
	}

	ds, err := sql.NewDatastore(conn)
	if err != nil {
		fmt.Errorf("Cannot create new datastore %v", err)
	}

	return &Database{
		config:      c,
		Transaction: ds,
	}
}
