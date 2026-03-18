package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, location string) error {

	if location == "" {
		return errors.New("usage: explore <location-name>")
	}

	locationResp, err := cfg.pokeapiClient.ExploreLocation(location)
	if err != nil {
		return err
	}

	for _, encounter := range locationResp.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}
