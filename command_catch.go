package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, name string) error {

	if name == "" {
		return errors.New("usage: catch <pokemon-name>")
	}

	fmt.Printf("Throwing a Pokeball at %s...", name)

	pokemonResp, err := cfg.pokeapiClient.CatchPokemon(name)
	if err != nil {
		return err
	}

	//catch the pokemon

	roll := rand.Intn(pokemonResp.Base_Experience)
	baseCatchChance := 50

	if roll < baseCatchChance {
		fmt.Printf("Caught %s!", name)
		fmt.Println()
		cfg.Pokedex[pokemonResp.Name] = pokemonResp
	} else {
		fmt.Printf("%s got away!", name)
		fmt.Println()
	}

	return nil
}
