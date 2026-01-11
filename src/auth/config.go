package auth

type Config struct {
	ClientID     string   `yaml:"clientID"`
	ClientSecret string   `yaml:"clientSecret"`
	CallbackURL  string   `yaml:"callbackURL"`
	Scopes       []string `yaml:"scopes"`
}
