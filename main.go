package main

import (
	"time"

	"github.com/hercules2209/pokedexcli/config"
	"github.com/hercules2209/pokedexcli/internal/api"
)

func main() {
	pokeClient := api.NewClient(5*time.Second, time.Minute*5)
	cfg := config.New("https://pokeapi.co/api/v2", pokeClient)
	startRepl(cfg)
}
