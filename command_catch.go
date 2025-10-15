package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

var m map[string]Pokemon = make(map[string]Pokemon)

const secretNo int = 7

func FetchCatchPokemon(url string) (Pokemon, []byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, nil, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return Pokemon{}, nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, nil, err
	}

	var pokemon Pokemon
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return Pokemon{}, nil, err
	}

	return pokemon, body, nil
}

func catchPokemon(experience int) bool {

	switch {
	case experience > 0 && experience < 60:
		for i := 0; i < 6; i++ {
			
			guess := rand.Intn(12 - 5) + 5
			if guess != secretNo {
				continue
			} else {
				return true
			}
		}
	case experience > 60 && experience < 95:
		for i := 0; i < 4; i++ {
			
			guess := rand.Intn(12 - 5) + 5
			if guess != secretNo {
				continue
			} else {
				return true
			}
		}
	case experience >= 95:
		for i := 0; i < 3; i++ {
			guess := rand.Intn(12 - 5) + 5
			if guess != secretNo {
				continue
			} else {
				return true
			}
		}
	}

	return false
}


func commandCatch(config *paginationConfig, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	url := "https://pokeapi.co/api/v2/pokemon/" + args[0]

	page, _, err := FetchCatchPokemon(url)
	if err != nil {
		return err
	}

	_, ok := m[page.Name]
	if ok {
		fmt.Printf("%s has already been caught\n", page.Name)
		return nil
	}

	caught := catchPokemon(page.BaseExperience)
	if !caught {
		fmt.Printf("%s escaped!\n", page.Name)
	} else {
		fmt.Printf("%s was caught!\n", page.Name)
		fmt.Print("You may now inspect it with the inspect command.\n")
		m[page.Name] = page
	}

	return nil

}


