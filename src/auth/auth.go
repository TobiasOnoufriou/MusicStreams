package auth

import (
	"context"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type Authenticator struct {
	*oidc.Provider
	oauth2.Config
}

func New(cfg *Config) (*Authenticator, error) {
	provider, err := oidc.NewProvider(
		context.Background(),
		"https://dev-xcts13bpnw56zu4z.us.auth0.com/",
	)
	if err != nil {
		return nil, err
	}

	// Need to parse the config into here.
	conf := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.CallbackURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       cfg.Scopes,
	}

	return &Authenticator{
		Provider: provider,
		Config:   conf,
	}, nil
}
