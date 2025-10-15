package main

import (
	"fmt"
	"errors"
)


func commandInspect(config *paginationConfig, args ...string) error {
	if len(args) != 1 {
		return errors.New("only one pokemon name is required")
	}

	pokemon := args[0]

	value, ok := m[pokemon]
	if !ok {
		fmt.Print("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", value.Name)
	fmt.Printf("Height: %d\n", value.Height)
	fmt.Printf("Weight: %d\n", value.Weight)
	fmt.Print("Stats: \n")
	for _, s := range value.Stats {
		fmt.Printf(" -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Print("Types: \n")
	for _, t := range value.Types {
		fmt.Printf(" -%s\n", t.Type.Name)
	}

	return nil
}