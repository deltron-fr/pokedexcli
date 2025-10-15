package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/deltron-fr/pokedexcli/internal/pokeapi"
	"github.com/deltron-fr/pokedexcli/internal/pokecache"
)

const interval = (5 * time.Second)

var cache *pokecache.Cache = pokecache.NewCache(interval)

func commandMap(config *paginationConfig, areaName string) error {
	url := config.Next

	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?limit=20"
	}

	data, exists := cache.Get(url)
	if !exists {

		page, body, err := pokeapi.FetchLocationPage(url)
		if err != nil {
			return err
		}

		for i := 0; i < len(page.Area); i++ {
			fmt.Printf("%v\n", page.Area[i].Name)
		}

		config.Next = page.Next
		config.Previous = page.Previous

		cache.Add(url, body)

	} else {
		fmt.Printf("key found, value: %v", data)
		p := &pokeapi.Location{}
		err := json.Unmarshal(data, p)
		if err != nil {
			return err
		}

		for i := 0; i < len(p.Area); i++ {
			fmt.Printf("%v\n", p.Area[i].Name)
		}

		config.Next = p.Next
		config.Previous = p.Previous

	}

	return nil

}

func commandMapB(config *paginationConfig, areaName string) error {
	url := config.Previous
	if url == "" {
		fmt.Print("you're on the first page!")
	}

	data, exists := cache.Get(url)
	if !exists {
		page, body, err := pokeapi.FetchLocationPage(url)
		if err != nil {
			return err
		}

		for i := 0; i < len(page.Area); i++ {
			fmt.Printf("%v\n", page.Area[i].Name)
		}

		config.Next = page.Next
		config.Previous = page.Previous

		cache.Add(url, body)

	} else {
		p := &pokeapi.Location{}
		err := json.Unmarshal(data, p)
		if err != nil {
			return err
		}

		for i := 0; i < len(p.Area); i++ {
			fmt.Printf("%v\n", p.Area[i].Name)
		}

		config.Next = p.Next
		config.Previous = p.Previous
	}

	return nil

}
