package api

import (
	"encoding/json"
	"fmt"
)

func FetchPokemon(c *Client, url string) (*Pokemon, error) {
	if url == "" {
		return nil, fmt.Errorf("url required")
	}

	b, err := c.getBytes(url)
	if err != nil {
		return nil, err
	}
	var pkmn Pokemon
	if err := json.Unmarshal(b, &pkmn); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}
	return &pkmn, nil
}
