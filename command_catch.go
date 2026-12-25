package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Need to catch exactly one pokemon")
	}
	fmt.Printf("Throwing a Pokeball at %s... \n", args[0])
	res, err := fetchPokemon(args[0])
	if err != nil {
		return err
	}
	threshold := 50
	if res.BaseEXP <= 0 {
		return fmt.Errorf("BaseEXP needs to be greater than 0")
	}
	num := rand.Intn(res.BaseEXP)
	
	if num < threshold {
		cfg.caught[args[0]] = res
		fmt.Printf("%s was caught! \n", args[0])
	} else {
		fmt.Printf("%s escaped! \n", args[0])
	}
	
	return nil
}