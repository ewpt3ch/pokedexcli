package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, _ string) error {

	if len(cfg.Pokedex) == 0 {
		return errors.New("Catch some Pokemon first!")
	}

	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.Pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}
