package cmd

import (
	"music/src/database"
	"music/src/database/sql"
)

// This needs to change at some point
func NewDatbase(c *sql.Config) *database.Database {
	return database.NewDatabase(c)
}
