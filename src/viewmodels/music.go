package viewmodels

import "music/src/models"

type Music struct {
}

func (m *Music) ToAPI() *models.Music {
	return &models.Music{}
}
