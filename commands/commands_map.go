package commands

import (
	"fmt"

	"github.com/harshaditya-sharma/pokedexcli/config"
	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func commandMap(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}

	var url string
	if cfg.Next != nil && *cfg.Next != "" {
		url = *cfg.Next
	} else if cfg.Next == nil && cfg.Prev == nil {
		url = cfg.BaseURL + "/location-area"
	} else {
		fmt.Println("you're on the last page")
		return nil
	}

	page, err := api.FetchLocationAreaPage(cfg.PokeClient, url)
	if err != nil {
		return err
	}

	for _, r := range page.Results {
		fmt.Println(r.Name)
	}

	cfg.Next = page.Next
	cfg.Prev = page.Previous
	return nil
}

func commandMapB(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("nil config")
	}

	if cfg.Prev == nil || *cfg.Prev == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	page, err := api.FetchLocationAreaPage(cfg.PokeClient, *cfg.Prev)
	if err != nil {
		return err
	}

	for _, r := range page.Results {
		fmt.Println(r.Name)
	}

	cfg.Next = page.Next
	cfg.Prev = page.Previous
	return nil
}
