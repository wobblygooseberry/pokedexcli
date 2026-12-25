package main

import (
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Need exactly one argument to inspect")
	}
	pokemon, ok := cfg.caught[args[0]]
	if !ok {
		return fmt.Errorf("You haven't caught this pokemon yet")
	}
	
	fmt.Printf("Name: %s \n", pokemon.Name)
	fmt.Printf("Height: %d \n", pokemon.Height)
	fmt.Printf("Weight: %d \n", pokemon.Weight)
	fmt.Println("Stats: ")
	for _, stat := range pokemon.Stats {
		fmt.Printf(" -%s: %d \n", stat.Stat.Name, stat.BaseSTAT)
	}
	fmt.Println("Types: ")
	for _, t := range pokemon.Types {
		fmt.Printf(" - %s \n", t.Type.Name)
	}
	return nil
}