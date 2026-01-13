package cmd

import (
	"log"
	"music/src/auth"
	"music/src/database/sql"
	"music/src/music"
	"os"

	"github.com/goccy/go-yaml"
)

// Config
type Config struct {
	Database *sql.Config   `yaml:"database"`
	Music    *music.Config `yaml:"music"`
	Auth     *auth.Config  `yaml:"auth"`
}

func NewConfig() *Config {
	var c Config
	file, err := os.ReadFile("./config.yml")
	if err != nil {
		log.Fatalf("Error finding config %v", err)
	}

	err = yaml.Unmarshal(file, &c)
	if err != nil {
		log.Fatalf("Error unmarshalling %v", err)
	}

	if c.Auth == nil {
		log.Fatalf("Auth not populated")
	}

	if c.Database == nil {
		log.Fatalf("Database not populated")
	}

	if c.Music == nil {
		log.Fatalf("Music not populated")
	}

	return &c
}
