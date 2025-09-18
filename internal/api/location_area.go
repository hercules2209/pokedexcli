package api

import (
	"encoding/json"
	"fmt"
)

func FetchLocationArea(c *Client, url string) (*LocationArea, error) {
	if url == "" {
		return nil, fmt.Errorf("url required")
	}

	b, err := c.getBytes(url)
	if err != nil {
		return nil, err
	}
	var area LocationArea
	if err := json.Unmarshal(b, &area); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	return &area, nil
}

func FetchLocationAreaPage(c *Client, url string) (*LocationAreaPage, error) {
	if url == "" {
		return nil, fmt.Errorf("url required")
	}

	b, err := c.getBytes(url)
	if err != nil {
		return nil, err
	}

	var page LocationAreaPage
	if err := json.Unmarshal(b, &page); err != nil {
		return nil, fmt.Errorf("error parsing response: %w", err)
	}

	return &page, nil
}
