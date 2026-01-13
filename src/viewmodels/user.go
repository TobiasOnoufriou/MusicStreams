package viewmodels

import "music/src/models"

type User struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Username string `json:"username"`
}

func (u User) ToAPI(authUserID string) *models.User {
	return &models.User{
		Email:    u.Email,
		Username: u.Username,
		AuthSub:  authUserID,
	}
}
