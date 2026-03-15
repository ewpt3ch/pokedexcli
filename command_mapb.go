package main

import (
	"fmt"
	"github.com/ewpt3ch/pokedexcli/internal/pokeapi"
)

func commandMapb(cfg *config) error {
	if cfg.Prev == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	apiResults, err := pokeapi.PokeClient(cfg.Prev)
	if err != nil {
		fmt.Println(err)
	}

	for _, location := range apiResults.Results {
		fmt.Println(location.Name)
	}
	cfg.Next = cfg.Prev
	if apiResults.Previous == nil {
		cfg.Prev = ""
	} else {
		cfg.Prev = *apiResults.Previous
	}
	return nil
}
