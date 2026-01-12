package login

import (
	"crypto/rand"
	"encoding/base64"
	"log"
	"music/src/auth"
	"music/src/database"
	"music/src/viewmodels"
	"net/http"

	"github.com/auth0/go-auth0/v2/authentication"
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
	// state, err := generateRandomState()
	// if err != nil {
	// 	ctx.String(http.StatusInternalServerError, err.Error())
	// 	return
	// }

	// _, err := generateRandomState()
	// if err != nil {
	// 	ctx.String(http.StatusInternalServerError, err.Error())
	// 	return
	// }

	authClient, err := authentication.New(
		ctx,
		"https://dev-xcts13bpnw56zu4z.us.auth0.com",
		authentication.WithClientID(s.auth.ClientID),
		authentication.WithClientSecret(s.auth.ClientSecret),
	)

	token, err := authClient.OAuth.LoginWithPassword(ctx,
		oauth.LoginWithPasswordRequest{
			Username: u.Username,
			Password: u.Password,
			Scope:    "openid profile email offline_access",
		},
		oauth.IDTokenValidationOptions{},
	)

	if err != nil {
		return
	}

	ctx.JSON(http.StatusOK, token)

	// session := sessions.Default(ctx)
	// session.Set("state", state)
	// if err := session.Save(); err != nil {
	// 	ctx.String(http.StatusInternalServerError, err.Error())
	// 	return
	// }

	// ctx.Redirect(http.StatusTemporaryRedirect, s.auth.AuthCodeURL(state, oidc.Nonce(nonce)))
}

func (s *Service) Register(ctx *gin.Context, u viewmodels.User) {
	authAPI, err := authentication.New(
		ctx,
		"https://dev-xcts13bpnw56zu4z.us.auth0.com",
		authentication.WithClientID(s.auth.ClientID),
		authentication.WithClientSecret(s.auth.ClientSecret),
	)

	if err != nil {
		// Don't do log.Fatalf kills the app
		log.Fatalf("failed to initialise the Auth0 authentication api")
		return
	}

	userData := authdatabase.SignupRequest{
		Connection: "Username-Password-Authentication",
		Username:   u.Username,
		Password:   u.Password,
		Email:      u.Email,
	}

	_, err = authAPI.Database.Signup(ctx, userData)
	if err != nil {
		//log.Fatalf("Could not create new user")
		return
	}

	user := u.ToAPI()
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
