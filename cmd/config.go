package cmd

import (
	"log"
	"music/src/database/sql"
	"os"

	"github.com/goccy/go-yaml"
)

// Config
type Config struct {
	*sql.Config `yaml:"database"`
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
