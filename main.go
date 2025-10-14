package main

import (
	"time"

	"github.com/harshaditya-sharma/pokedexcli/config"
	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func main() {
	pokeClient := api.NewClient(5*time.Second, time.Minute*5)
	cfg := config.New("https://pokeapi.co/api/v2", pokeClient)
	startRepl(cfg)
}
