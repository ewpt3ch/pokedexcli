package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"

	"github.com/ewpt3ch/pokedexcli/internal/pokeapi"
)

func cleanInput(text string) []string {
	normalized := strings.ToLower(text)
	splitstring := strings.Fields(normalized)
	return splitstring
}

type cliCommand struct {
	name				string
	description	string
	callback		func(*config) error
}

type config struct {
	pokeapiClient pokeapi.Client
	Next *string
	Prev *string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand {
		"exit": {
			name:					"exit",
			description:	"Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name:					"help",
			description:	"Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name:					"map",
			description:	"Displays the names of 20 location areas in Pokemon,\nSubsequent calls display the next 20",
			callback: commandMap,
		},
		"mapb": {
			name:					"mapb",
			description:	"Displays the prev 20 location areas",
			callback: commandMapb,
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

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg)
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
