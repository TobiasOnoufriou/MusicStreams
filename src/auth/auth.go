package auth

import (
	"context"

	"github.com/auth0/go-auth0/v2/authentication"
	"github.com/coreos/go-oidc/v3/oidc"
)

type Authenticator struct {
	*oidc.Provider
	AuthClient *authentication.Authentication
}

func New(cfg *Config) (*Authenticator, error) {
	provider, err := oidc.NewProvider(
		context.Background(),
		cfg.DomainURL+"/",
	)
	if err != nil {
		return nil, err
	}

	authClient, err := authentication.New(
		context.Background(),
		cfg.DomainURL,
		authentication.WithClientID(cfg.ClientID),
		authentication.WithClientSecret(cfg.ClientSecret),
	)

	if err != nil {
		return nil, err
	}

	return &Authenticator{
		Provider:   provider,
		AuthClient: authClient,
	}, nil
}
