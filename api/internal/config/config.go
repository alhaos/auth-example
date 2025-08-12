package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	Address string `yaml:"address"`
}

// New constructor for Config struct from
func New(filename string) (*Config, error) {
	c := new(Config)
	err := cleanenv.ReadConfig(filename, c)
	if err != nil {
		return nil, err
	}
	return c, nil
}
