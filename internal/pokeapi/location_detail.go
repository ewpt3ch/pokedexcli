package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// Details of a location
func (c *Client) ExploreLocation(location string) (LocationResp, error) {
	url := baseURL + "/location-area/" + location

	//hit the cache, see if there
	if val, ok := c.cache.Get(url); ok {
		locationResp := LocationResp{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return LocationResp{}, err
		}

		return locationResp, nil
	}

	//not in the cache, hit the api
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationResp{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationResp{}, err
	}
	defer res.Body.Close()

	jsonData, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResp{}, err
	}

	locationResp := LocationResp{}
	if err := json.Unmarshal(jsonData, &locationResp); err != nil {
		return LocationResp{}, err
	}

	c.cache.Add(url, jsonData)
	return locationResp, nil
}
