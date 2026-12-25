package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.caught) == 0 {
		return fmt.Errorf("You have no pokemon in your pokedex")
	}
	fmt.Println("Your Pokedex: ")
	for _, p := range cfg.caught {
		fmt.Printf(" - %s \n", p.Name)
	}
	return nil
}