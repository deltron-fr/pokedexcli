package main

import (
	"fmt"

	"github.com/deltron-fr/pokedexcli/internal/pokeapi"
)

func commandMap(config *paginationConfig) error {
	url := config.Next
	
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?limit=20"
	}

	page, err := pokeapi.FetchLocationPage(url)
	if err != nil {
		return err
	}

	for i := 0; i < 20; i++ {
		fmt.Printf("%v\n", page.Area[i].Name)
	}

	config.Next = page.Next
	config.Previous = page.Previous
	return nil

}

func commandMapB(config *paginationConfig) error {
	url := config.Previous
	if url == "" {
		fmt.Print("you're on the first page")
		return nil
	}

	page, err := pokeapi.FetchLocationPage(url)
	if err != nil {
		return err
	}

	for i := 0; i < 20; i++ {
		fmt.Printf("%v\n", page.Area[i].Name)
	}

	config.Next = page.Next
	config.Previous = page.Previous
	return nil

}