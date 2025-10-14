package api

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/harshaditya-sharma/pokedexcli/internal/pokecache"
)

type Client struct {
	cache      *pokecache.Cache
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) *Client {
	return &Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
func (c *Client) getBytes(url string) ([]byte, error) {
	if c == nil {
		return nil, fmt.Errorf("nil client")
	}
	if url == "" {
		return nil, fmt.Errorf("url required")
	}
	if c.cache != nil {
		if b, ok := c.cache.Get(url); ok {
			return b, nil
		}
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch resource: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %v", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response %w", err)
	}

	if c.cache != nil {
		_ = c.cache.Add(url, b)
	}

	return b, nil
}
