package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/harshaditya-sharma/pokedexcli/commands"
	"github.com/harshaditya-sharma/pokedexcli/config"
)

func startRepl(cfg *config.Config) {
	sc := bufio.NewScanner(os.Stdin)
	cmds := commands.GetCommands()

	for {
		fmt.Print("Pokedex > ")
		if !sc.Scan() {
			if err := sc.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "error reading input:", err)
			}
			break
		}

		input := sc.Text()
		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		command := words[0]
		if len(words) > 1 {
			cfg.Arguments = words[1:]
		}
		if comm, ok := cmds[command]; ok {
			if err := comm.Callback(cfg); err != nil {
				if err == commands.ErrExit {
					break
				}
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error reading input:", err)
	}
}

func cleanInput(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{}
	}
	text = strings.ToLower(text)
	return strings.Fields(text)
}
