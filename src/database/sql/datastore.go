package sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx"
)

type Datastore struct {
	Connection *pgx.Conn
}

// Handle the new
func NewDatastore(ctx context.Context, cfg *Config) (*Datastore, error) {
	// Handle the connection string in here. which is done in the database.
	conf := pgx.ConnConfig{
		User:     cfg.Name,
		Password: cfg.Password,
		Host:     cfg.Host,
		Port:     cfg.Port,
	}

	conn, err := pgx.Connect(conf)
	if err != nil {
		fmt.Errorf("fuck bro we cant connect!", err)
		return nil, nil
	}

	return &Datastore{
		Connection: conn,
	}, nil
}
