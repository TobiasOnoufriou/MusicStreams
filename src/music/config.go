package music

type Config struct {
	Cloud      bool   `yaml:"cloud"`
	BucketName string `yaml:"bucket"`
	Region     string `yaml:"region"`
	Endpoint   string `yaml:"endpoint"`
}
