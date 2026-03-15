package main

import (
	"fmt"
	"github.com/ewpt3ch/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config) error {
	apiResults, err := pokeapi.PokeClient(cfg.Next)
	if err != nil {
		fmt.Println(err)
	}

	for _, location := range apiResults.Results {
		fmt.Println(location.Name)
	}
	if apiResults.Previous == nil {
		cfg.Prev = ""
	} else {
		cfg.Prev = *apiResults.Previous
	}
	cfg.Next = *apiResults.Next
	return nil
}


