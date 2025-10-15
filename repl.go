package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type commandFunc func(*paginationConfig, ...string) error

type cliCommand struct {
	name        string
	description string
	callback    commandFunc
}

type paginationConfig struct {
	Next     string
	Previous string
}

func commands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 world locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 locations",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Displays the pokemons in a particular area",
			callback:    commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Catches a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Displays information about an already caught pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Lists out all caught pokemons",
			callback: commandPokedex,
		},
	}

	return commands
}

func cleanInput(text string) []string {
	var pokemons []string

	s := strings.TrimSpace(text)
	strParts := strings.Split(s, " ")

	for _, p := range strParts {
		pokemons = append(pokemons, strings.ToLower(p))
	}

	return pokemons
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := &paginationConfig{}

	for {
		fmt.Print("Pokedex >")

		if scanner.Scan() {
			userInput := scanner.Text()
			s := cleanInput(userInput)

			if len(s) == 0 {
				continue
			}

			args := []string{}
			if len(s) > 0 {
				args = s[1:]
			}

			commands := commands()
			if value, exists := commands[s[0]]; exists {
				value.callback(cfg, args...)
			} else {
				fmt.Print("Unknown command")
			}

			fmt.Print("\n")

		}
	}
}
