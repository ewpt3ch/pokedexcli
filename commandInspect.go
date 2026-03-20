package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, name string) error {

	if name == "" {
		return errors.New("usage: inspect <pokemon-name>")
	}

	pokemon, exists := cfg.Pokedex[name]
	if exists {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, t := range pokemon.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}
	} else {
		fmt.Printf("%s has not been caught yet.", pokemon)
		fmt.Println()
	}

	return nil
}
