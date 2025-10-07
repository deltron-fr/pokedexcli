package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func commandMap(config *paginationConfig) error {
	url := config.Next
	
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?limit=20"
	}

	page, err := fetchLocationPage(url)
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

func fetchLocationPage(url string) (Location, error){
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

func commandMapB(config *paginationConfig) error {
	url := config.Previous
	if url == "" {
		fmt.Print("you're on the first page")
		return nil
	}

	page, err := fetchLocationPage(url)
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