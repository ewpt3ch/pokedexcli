package main

import (
	"errors"
	"fmt"
)

func commandMap(cfg *config, _ string) error {
	apiResults, err := cfg.pokeapiClient.ListLocations(cfg.Next)
	if err != nil {
		return err
	}

	for _, location := range apiResults.Results {
		fmt.Println(location.Name)
	}

	cfg.Prev = apiResults.Previous
	cfg.Next = apiResults.Next

	return nil
}

func commandMapb(cfg *config, _ string) error {
	if cfg.Prev == nil {
		return errors.New("you're on the first page")
	}

	apiResults, err := cfg.pokeapiClient.ListLocations(cfg.Prev)
	if err != nil {
		return err
	}

	for _, location := range apiResults.Results {
		fmt.Println(location.Name)
	}

	cfg.Next = apiResults.Next
	cfg.Prev = apiResults.Previous

	return nil
}
