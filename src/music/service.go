package music

import (
	"fmt"
	"music/src/database"
)

type Service struct {
	db *database.Database
	// TODO: Add database handler.
}

func NewService(db *database.Database) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) UploadMusicFile() bool {
	fmt.Println("Yep the input worked")
	return false
}
