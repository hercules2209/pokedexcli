package commands

import (
	"github.com/harshaditya-sharma/pokedexcli/config"
)

type cliCommand struct {
	Name        string
	Description string
	Callback    func(*config.Config) error
}

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help":    {"help", "Displays a help message", commandHelp},
		"exit":    {"exit", "Exit the Pokedex", commandExit},
		"map":     {"map", "Display names of 20 location areas", commandMap},
		"mapb":    {"mapb", "Display previous 20 location areas", commandMapB},
		"explore": {"explore", "", commandExplore},
		"catch":   {"catch", "", commandCatch},
		"inspect": {"inspect", "", commandInspect},
		"pokedex": {"pokedex", "", commanPokedex},
	}
}
