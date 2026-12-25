package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)

type cliCommand struct {
	name 	    string
	description string
	callback func(*config, ...string) error
}

type config struct {
	commands map[string]cliCommand
	nextLocationsURL *string
	prevLocationsURL *string
	caught map[string]PokemonResponse
}
	

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	trim := strings.TrimSpace(text)
	split := strings.Fields(trim)
	return split
}

func startRepl(cfg *config, args ...string) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			text := scanner.Text()
			cleanse := cleanInput(text)
			if len(cleanse) <= 0 {
				fmt.Println("Need a valid input command")
				continue
			}
			command := cleanse[0]
			cmd, ok := cfg.commands[command]
		
			if ok {
				err := cmd.callback(cfg, cleanse[1:]...)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}