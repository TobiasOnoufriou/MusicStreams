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
	sql   *sql.Config   `yaml:"database"`
	music *music.Config `yaml:"music"`
	auth  *auth.Config  `yaml:"auth"`
}

func NewConfig() *Config {
	var c Config
	file, err := os.ReadFile("config.yml")
	if err != nil {
		log.Fatalf("Error finding config %w", err)
	}

	err = yaml.Unmarshal(file, &c)
	if err != nil {
		log.Fatalf("Error unmarshalling %w", err)
	}

	return &c
}
