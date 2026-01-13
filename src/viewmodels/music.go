package viewmodels

import "music/src/models"

type Music struct {
	MusicReference string `json:"musicReference"`
}

func (m *Music) ToAPI() *models.Music {
	return &models.Music{}
}
