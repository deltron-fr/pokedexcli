package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"errors"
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

func commandExplore(config *paginationConfig, args ...string) error {

	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	url := "https://pokeapi.co/api/v2/location-area/" + args[0]

	page, _, err := FetchPokemons(url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", args[0])
	fmt.Print("Found Pokemon:\n")

	
	for _, n := range page.PokemonEncouters {
		fmt.Printf("- %v\n", n.Pokemon.Name)
	}

	return nil
}
