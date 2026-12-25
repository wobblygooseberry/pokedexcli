package main

import (
	"fmt"
)

func commandMap(cfg *config, args ...string) error {
	if cfg.nextLocationsURL == nil {
		return fmt.Errorf("You're on the last page")
	}
	res, err := fetchMap(cfg.nextLocationsURL)
	if err != nil {
		return err
	}
	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Prev
	for _, loc := range res.Result {
		fmt.Println(loc.Name)
	}
	
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return fmt.Errorf("You're on the first page")
	}
	res, err := fetchMap(cfg.prevLocationsURL)
	if err != nil {
		return err
	}
	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Prev
	for _, loc := range res.Result {
		fmt.Println(loc.Name)
	}
	
	return nil
}