package commands

import (
	"fmt"
	"strings"

	"github.com/harshaditya-sharma/pokedexcli/config"
	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func commandExplore(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}
	if len(cfg.Arguments) != 1 {
		return fmt.Errorf("explore expects 1 argument got %v", len(cfg.Arguments))
	}

	name := strings.TrimSpace(cfg.Arguments[0])
	if name == "" {
		return fmt.Errorf("received empty arguments")
	}

	url := cfg.BaseURL + "/location-area/" + name
	area, err := api.FetchLocationArea(cfg.PokeClient, url)
	if err != nil {
		if strings.Contains(err.Error(), "bad status: 404") {
			return fmt.Errorf("location-area %q not found", name)
		}
		return err
	}

	fmt.Printf("Exploring %v...\n", cfg.Arguments[0])
	fmt.Println("Found Pokemon:")
	for _, enct := range area.PokemonEncounters {
		fmt.Printf("%s\n", enct.Pokemon.Name)
	}
	return nil
}
