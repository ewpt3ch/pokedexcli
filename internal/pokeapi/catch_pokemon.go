package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// get details of individual pokemon
func (c *Client) CatchPokemon(pokemon string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + pokemon

	//hit the cache, see if there
	if val, ok := c.cache.Get(url); ok {
		pokemonResp := Pokemon{}
		err := json.Unmarshal(val, &pokemonResp)
		if err != nil {
			return Pokemon{}, err
		}

		return pokemonResp, nil
	}

	//not in cache, hit the api
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	jsonData, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	pokemonResp := Pokemon{}
	if err := json.Unmarshal(jsonData, &pokemonResp); err != nil {
		return Pokemon{}, err
	}

	c.cache.Add(url, jsonData)
	return pokemonResp, nil
}
