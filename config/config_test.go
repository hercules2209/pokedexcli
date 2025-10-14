package config

import (
	"reflect"
	"testing"

	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func TestNew(t *testing.T) {
	client := &api.Client{}
	base := "https://example.test/base"

	cfg := New(base, client)
	if cfg == nil {
		t.Fatalf("New returned nil")
	}

	if cfg.BaseURL != base {
		t.Fatalf("BaseURL = %q; want %q", cfg.BaseURL, base)
	}

	if !reflect.DeepEqual(cfg.PokeClient, client) {
		t.Fatalf("PokeClient mismatch: got %+v want %+v", cfg.PokeClient, client)
	}

	if cfg.Next != nil {
		t.Fatalf("Next = %v; want nil", cfg.Next)
	}
	if cfg.Prev != nil {
		t.Fatalf("Prev = %v; want nil", cfg.Prev)
	}
}
