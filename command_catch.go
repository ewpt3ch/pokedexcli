package main

import (
	"errors"
	"fmt"
)

func commandCatch(cfg *config, pokemon string) error {

	if pokemon == "" {
		return errors.New("usage: catch <pokemon-name>")
	}

	fmt.Printf("Throwing a Pokeball at %s...", pokemon)

	pokemonResp, err := cfg.pokeapiClient.CatchPokemon(pokemon)
	if err != nil {
		return err
	}

	fmt.Printf("%+v\n", pokemonResp)

	return nil
}
