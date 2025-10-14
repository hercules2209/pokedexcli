package commands

import (
	"fmt"

	"github.com/harshaditya-sharma/pokedexcli/config"
)

func commandHelp(cfg *config.Config) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n")
	for _, v := range GetCommands() {
		fmt.Printf("%s:%s\n", v.Name, v.Description)
	}
	return nil
}
