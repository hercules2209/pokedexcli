package commands

import (
	"errors"
	"fmt"

	"github.com/hercules2209/pokedexcli/config"
)

var ErrExit = errors.New("exit")

func commandExit(cfg *config.Config) error {
	fmt.Printf("Closing the Pokedex... Goodbye!")
	return ErrExit
}
