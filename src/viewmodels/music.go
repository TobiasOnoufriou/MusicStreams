package viewmodels

import "music/src/models"

type Music struct {
}

func ToAPI() *models.Music {
	return &models.Music{}
}
