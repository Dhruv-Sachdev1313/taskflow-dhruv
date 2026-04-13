package configs

type Config struct {
	Port string `env:"PORT" envDefault:"8080"`
}

func New() *Config {
	return &Config{}
}
