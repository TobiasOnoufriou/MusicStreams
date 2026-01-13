package auth

type Config struct {
	DomainURL    string   `yaml:"domainURL"`
	AudienceURL  string   `yaml:"audienceURL"`
	ClientID     string   `yaml:"clientID"`
	ClientSecret string   `yaml:"clientSecret"`
	CookieSecret string   `yaml:"cookieSecret"`
	CallbackURL  string   `yaml:"callbackURL"`
	Scopes       []string `yaml:"scopes"`
}
