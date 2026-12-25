package main

import "fmt"

func commandExplore(_ *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("Need exactly one area")
	}
	fmt.Printf("Exploring %s... \n", args[0])
	res, err := fetchLocation(args[0])
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon: ")
	for _, loc := range res.Encounter {
		fmt.Printf(" - %s \n", loc.Pokemon.Name)
	}

	return nil
}