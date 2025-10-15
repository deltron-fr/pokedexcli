package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func FetchPokemons(url string) (PokemonEncouters, []byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonEncouters{}, nil, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return PokemonEncouters{}, nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonEncouters{}, nil, err
	}

	var pokemon PokemonEncouters
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return PokemonEncouters{}, nil, err
	}

	return pokemon, body, nil
}

type PokemonEncouters struct {
	PokemonEncouters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(config *paginationConfig, locationName string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + locationName

	if locationName == "" {
		return nil
	}

	page, _, err := FetchPokemons(url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationName)
	fmt.Print("Found Pokemon:\n")

	
	for _, n := range page.PokemonEncouters {
		fmt.Printf("- %v\n", n.Pokemon.Name)
	}

	return nil
}
