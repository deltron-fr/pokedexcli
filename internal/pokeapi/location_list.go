package pokeapi

import (
	"encoding/json"
	"net/http"
	"io"
)

func FetchLocationPage(url string) (Location, []byte, error){
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, nil, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return Location{}, nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
    	return Location{}, nil, err
	}


	var location Location
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&location); err != nil {
		return Location{}, nil, err
	}

	return location, body, nil
}
