package pokeapi

import (
	"encoding/json"
	"net/http"
)

func FetchLocationPage(url string) (Location, error){
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer res.Body.Close()

	var location Location
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&location); err != nil {
		return Location{}, err
	}

	return location, nil
}
