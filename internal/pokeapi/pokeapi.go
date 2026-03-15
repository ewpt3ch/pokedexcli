package pokeapi

import (
	"net/http"
	"encoding/json"
	"io"
)

type LocationAreaResp struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func PokeClient(url string) (LocationAreaResp, error) {

res, err := http.Get(url)
	if err != nil {
		return LocationAreaResp{}, err
	}
	defer res.Body.Close()

	jsonData, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResp{}, err
	}

	var apiResults LocationAreaResp
	if err := json.Unmarshal(jsonData, &apiResults); err != nil {
		return LocationAreaResp{}, err
	}
	return apiResults, nil
}

