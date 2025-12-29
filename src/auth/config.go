package auth

type Config struct {
	ClientID     string   `yaml: "clientID"`
	ClientSecret string   `yaml: "clientSecret"`
	CallbackURL  string   `yaml: "callback"`
	Scopes       []string `yaml: "scopesx"`
}
