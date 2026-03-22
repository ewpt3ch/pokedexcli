package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ewpt3ch/pokedexcli/internal/pokeapi"
)

func cleanInput(text string) []string {
	normalized := strings.ToLower(text)
	splitstring := strings.Fields(normalized)
	return splitstring
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	pokeapiClient pokeapi.Client
	Next          *string
	Prev          *string
	Pokedex       map[string]pokeapi.Pokemon
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
			description: "Displays the names of 20 location areas in Pokemon,\nSubsequent calls display the next 20",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the prev 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays pokemon found in a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempts to catch a pokemon, adds to Pokedex if successful",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Prints the name, height, weight, stats, and type(s) of a Pokemon you have caught",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints the names of pokemon you have caught.",
			callback:    commandPokedex,
		},
	}
}

func repl_start(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		arg := ""
		if len(words) > 1 {
			arg = words[1]
		}

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg, arg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}
