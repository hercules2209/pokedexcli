package commands

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/harshaditya-sharma/pokedexcli/config"
	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func commandCatch(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}
	if len(cfg.Arguments) != 1 {
		return fmt.Errorf("catch expects 1 argument got %v", len(cfg.Arguments))
	}

	name := strings.TrimSpace(cfg.Arguments[0])
	if name == "" {
		return fmt.Errorf("received empty arguments")
	}

	var pkmn *api.Pokemon
	var ok bool

	pkmn, ok = cfg.Pokedex[name]
	if !ok {
		url := cfg.BaseURL + "/pokemon/" + name
		fetched, err := api.FetchPokemon(cfg.PokeClient, url)
		if err != nil {
			if strings.Contains(err.Error(), "bad status: 404") {
				return fmt.Errorf("pokemon with name %s not found", name)
			}
			return err
		}
		pkmn = fetched
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pkmn.Name)

	normalizedExp := (float64(pkmn.BaseExperience) - 36.0) / 572.0
	if normalizedExp < 0 {
		normalizedExp = 0
	}
	if normalizedExp > 1 {
		normalizedExp = 1
	}

	hp := 50
	for _, s := range pkmn.Stats {
		if s.Stat.Name == "hp" {
			hp = s.BaseStat
			break
		}
	}
	normalizedHP := float64(hp) / 255.0
	if normalizedHP > 1 {
		normalizedHP = 1
	}

	normalizedWeight := float64(pkmn.Weight) / 1000.0
	if normalizedWeight > 1 {
		normalizedWeight = 1
	}

	difficulty := 0.6*normalizedExp + 0.3*normalizedHP + 0.1*normalizedWeight
	chance := 1.0 - difficulty

	if chance < 0.05 {
		chance = 0.05
	}
	if chance > 0.95 {
		chance = 0.95
	}

	if rand.Float64() < chance {
		cfg.Pokedex[pkmn.Name] = pkmn
		fmt.Printf("%s was caught!\n", pkmn.Name)
	} else {
		fmt.Printf("%s escaped!\n", pkmn.Name)
	}

	return nil
}
