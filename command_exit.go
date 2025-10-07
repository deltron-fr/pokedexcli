package main

import (
	"fmt"
	"os"
)


func commandExit(config *paginationConfig) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)

	return nil
}