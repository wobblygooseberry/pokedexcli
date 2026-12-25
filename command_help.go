package main

import (
	"fmt"
)

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: ")
	for _,v := range cfg.commands {
		fmt.Printf("%v: %v\n", v.name, v.description)
	}

	return nil
}