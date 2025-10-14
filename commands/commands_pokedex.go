package commands

import (
	"fmt"

	"github.com/harshaditya-sharma/pokedexcli/config"
)

func commanPokedex(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}

	if len(cfg.Pokedex) == 0 {
		return fmt.Errorf("No Pokemon caught")
	}
	fmt.Printf("Your Pokedex:\n")
	for k, _ := range cfg.Pokedex {
		fmt.Printf(" - %s\n", k)
	}
	return nil
}
