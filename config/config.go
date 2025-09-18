package config

import "github.com/hercules2209/pokedexcli/internal/api"

type Config struct {
	PokeClient *api.Client
	BaseURL    string
	Next       *string
	Prev       *string
	Arguments  []string
	Pokedex    map[string]*api.Pokemon
}

func New(baseURL string, client *api.Client) *Config {
	return &Config{
		PokeClient: client,
		BaseURL:    baseURL,
		Pokedex:    make(map[string]*api.Pokemon),
	}
}
