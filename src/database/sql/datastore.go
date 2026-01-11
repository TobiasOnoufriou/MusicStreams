package sql

import (
	"github.com/jackc/pgx"
)

type Datastore struct {
	*pgx.Conn
}

// Handle the new
func NewDatastore(conn *pgx.Conn) (*Datastore, error) {
	// Handle the connection string in here. which is done in the database.

	return &Datastore{
		conn,
	}, nil
}
