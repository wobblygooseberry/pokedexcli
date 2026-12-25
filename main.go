package main



func main() {
	url := "https://pokeapi.co/api/v2/location-area/"
	cfg := &config {
		commands: map[string]cliCommand {
			"help": {
				name: "help",
				description: "Displays a help message",
				callback: commandHelp,
			},
			"exit": {
				name: "exit",
				description: "Exit the Pokedex",
				callback: commandExit,
			},
			"map": {
				name: "map",
				description: "List the next 20 location areas",
				callback: commandMap, 
			},
			"mapb": {
				name: "mapb",
				description: "List the previous 20 location areas",
				callback: commandMapb, 
			},
			"explore": {
				name: "explore",
				description: "List all pokemon located in a location area",
				callback: commandExplore,
			},
			"catch": {
				name : "catch",
				description: "Throws a pokeball at specified pokemon to catch it",
				callback: commandCatch,
			},
			"inspect": {
				name: "inspect",
				description: "Inspects the traits of the pokemon in your pokedex",
				callback: commandInspect,
			},
			"pokedex": {
				name: "pokedex",
				description: "Lists the pokemon in your pokedex",
				callback: commandPokedex,
			},
		},
		nextLocationsURL: &url,
		prevLocationsURL: nil,
		caught: make(map[string]PokemonResponse),
	}
	startRepl(cfg)
}
