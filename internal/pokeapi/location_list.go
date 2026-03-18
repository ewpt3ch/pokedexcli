package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListLocations
func (c *Client) ListLocations(pageURL *string) (LocationAreaResp, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if val, ok := c.cache.Get(url); ok {
		locationResp := LocationAreaResp{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return LocationAreaResp{}, err
		}

		return locationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResp{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaResp{}, err
	}
	defer res.Body.Close()

	jsonData, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResp{}, err
	}

	var locationResp LocationAreaResp
	if err := json.Unmarshal(jsonData, &locationResp); err != nil {
		return LocationAreaResp{}, err
	}

	c.cache.Add(url, jsonData)
	return locationResp, nil
}
