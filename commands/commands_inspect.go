package commands

import (
	"fmt"
	"strings"

	"github.com/harshaditya-sharma/pokedexcli/config"
)

func commandInspect(cfg *config.Config) error {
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
	pkmn, ok := cfg.Pokedex[name]
	if !ok {
		return fmt.Errorf("you have not caught %s", name)
	}

	fmt.Printf("Name: %s\n", pkmn.Name)
	fmt.Printf("Height: %d\n", pkmn.Height)
	fmt.Printf("Weight: %d\n", pkmn.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range pkmn.Stats {
		fmt.Printf(" - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, types := range pkmn.Types {
		fmt.Printf(" - %s\n", types.Type.Name)
	}

	return nil
}
