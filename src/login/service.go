package login

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"music/src/auth"
	"music/src/database"
	"music/src/viewmodels"
	"net/http"

	authdatabase "github.com/auth0/go-auth0/v2/authentication/database"
	"github.com/auth0/go-auth0/v2/authentication/oauth"
	"github.com/gin-gonic/gin"
)

type Service struct {
	db   *database.Database
	auth *auth.Authenticator
}

func NewService(db *database.Database, auth *auth.Authenticator) *Service {
	return &Service{
		db:   db,
		auth: auth,
	}
}

func (s *Service) Login(ctx *gin.Context, u viewmodels.User) {
	token, err := s.auth.AuthClient.OAuth.LoginWithPassword(ctx,
		oauth.LoginWithPasswordRequest{
			Username: u.Username,
			Password: u.Password,
			Realm:    "Username-Password-Authentication",
			Audience: "https://api.local-music.dev",
			Scope:    "openid profile email",
		},
		oauth.IDTokenValidationOptions{},
	)

	if err != nil {
		return
	}

	ctx.JSON(http.StatusOK, token)
}

func (s *Service) Register(ctx *gin.Context, u viewmodels.User) {
	userData := authdatabase.SignupRequest{
		Connection: "Username-Password-Authentication",
		Username:   u.Username,
		Password:   u.Password,
		Email:      u.Email,
	}
	resp, err := s.auth.AuthClient.Database.Signup(ctx, userData)
	if err != nil {
		//log.Fatalf("Could not create new user")
		return
	}

	log.Println(resp.ID)
	user := u.ToAPI(resp.ID)
	s.db.InsertUser(user)
}

func generateRandomState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	state := base64.StdEncoding.EncodeToString(b)

	return state, nil
}
