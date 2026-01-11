package login

import (
	"crypto/rand"
	"encoding/base64"
	"music/src/auth"
	"music/src/database"
	"music/src/viewmodels"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-contrib/sessions"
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
	state, err := generateRandomState()
	if err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}

	nonce, err := generateRandomState()
	if err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}

	session := sessions.Default(ctx)
	session.Set("state", state)
	if err := session.Save(); err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}

	ctx.Redirect(http.StatusTemporaryRedirect, s.auth.AuthCodeURL(state, oidc.Nonce(nonce)))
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
