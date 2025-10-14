package commands

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/harshaditya-sharma/pokedexcli/config"
	"github.com/harshaditya-sharma/pokedexcli/internal/api"
)

func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	done := make(chan struct{})
	var buf bytes.Buffer
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	f()

	_ = w.Close()
	os.Stdout = old
	<-done
	return buf.String()
}

func TestGetCommands(t *testing.T) {
	cmds := GetCommands()
	want := []string{"help", "exit", "map", "mapb"}
	for _, k := range want {
		if _, ok := cmds[k]; !ok {
			t.Fatalf("expected command %q in commands map", k)
		}
		if cmds[k].Name != k {
			t.Fatalf("command %q Name = %q want %q", k, cmds[k].Name, k)
		}
	}
}

func TestCommandHelp(t *testing.T) {
	out := captureOutput(func() {
		if err := commandHelp(nil); err != nil {
			t.Fatalf("commandHelp returned error: %v", err)
		}
	})
	if !strings.Contains(out, "Welcome to the Pokedex") {
		t.Fatalf("help output missing greeting: %q", out)
	}
	for k := range GetCommands() {
		if !strings.Contains(out, k) {
			t.Fatalf("help output missing command %q: %q", k, out)
		}
	}
}

func TestCommandExit(t *testing.T) {
	out := captureOutput(func() {
		err := commandExit(nil)
		if err != ErrExit {
			t.Fatalf("commandExit returned %v want ErrExit", err)
		}
	})
	if !strings.Contains(out, "Closing the Pokedex") {
		t.Fatalf("exit output missing message: %q", out)
	}
}

func TestCommandMap_Success(t *testing.T) {
	jsonStr := `{
		"count": 1,
		"next": "http://example.test/next",
		"previous": null,
		"results":[{"name":"location-one","url":"/loc1"}]
	}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(jsonStr))
	}))
	defer ts.Close()

	client := api.NewClient(1*time.Second, 10*time.Second)
	cfg := &config.Config{
		PokeClient: client,
		BaseURL:    ts.URL,
	}

	out := captureOutput(func() {
		if err := commandMap(cfg); err != nil {
			t.Fatalf("commandMap returned error: %v", err)
		}
	})
	if !strings.Contains(out, "location-one") {
		t.Fatalf("map output missing location name: %q", out)
	}
	if cfg.Next == nil || *cfg.Next != "http://example.test/next" {
		t.Fatalf("expected cfg.Next to be set to next URL; got %v", cfg.Next)
	}
}

func TestCommandMapB_FirstPage(t *testing.T) {
	client := api.NewClient(1*time.Second, 10*time.Second)
	cfg := &config.Config{
		PokeClient: client,
		BaseURL:    "http://example.test",
		Prev:       nil,
	}
	out := captureOutput(func() {
		if err := commandMapB(cfg); err != nil {
			t.Fatalf("commandMapB returned error: %v", err)
		}
	})
	if !strings.Contains(out, "you're on the first page") {
		t.Fatalf("expected first page message; got %q", out)
	}
}

func TestCommandMapB_Success(t *testing.T) {
	jsonStr := `{
		"count": 1,
		"next": null,
		"previous": null,
		"results":[{"name":"location-prev","url":"/locp"}]
	}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(jsonStr))
	}))
	defer ts.Close()

	client := api.NewClient(1*time.Second, 10*time.Second)
	prevURL := ts.URL
	cfg := &config.Config{
		PokeClient: client,
		BaseURL:    ts.URL,
		Prev:       &prevURL,
	}

	out := captureOutput(func() {
		if err := commandMapB(cfg); err != nil {
			t.Fatalf("commandMapB returned error: %v", err)
		}
	})
	if !strings.Contains(out, "location-prev") {
		t.Fatalf("mapb output missing location name: %q", out)
	}
}
