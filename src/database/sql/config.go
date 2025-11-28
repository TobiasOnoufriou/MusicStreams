package sql

type Config struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
}

// func (c *Config) NewDatabaseConfig() *Config {
// 	return &Config{}
// }
