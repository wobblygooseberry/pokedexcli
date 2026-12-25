# Pokédex CLI

An interactive command-line Pokédex built in Go that allows users to explore Pokémon locations, catch Pokémon, and inspect their statistics using the PokéAPI.

## Features

- Interactive read-eval-print loop (REPL)
- REST API integration with PokéAPI
- In-memory caching with automatic expiration
- Concurrent cache cleanup using goroutines and mutexes
- Pokémon catching with probability based on base experience
- In-session storage of caught Pokémon
- Unit tests for caching and input parsing

## Commands

| Command | Description |
|---------|-------------|
| help | Display available commands |
| map | List the next 20 location areas |
| mapb | List the previous 20 location areas |
| explore <area> | List Pokémon found in a location |
| catch <pokemon> | Attempt to catch a Pokémon |
| inspect <pokemon> | Display a caught Pokémon's statistics and types |
| pokedex | List all caught Pokémon |
| exit | Exit the application |

## Getting Started

Clone the repository:

```bash
git clone https://github.com/wobblygooseberry/pokedexcli.git
cd pokedexcli
```

Run the application with Go installed:

```bash
go run .
```

## Example Usage

```text
Pokedex > explore canalave-city-area
Pokedex > catch pikachu
Pokedex > inspect pikachu
Pokedex > pokedex
```

## Running Tests

```bash
go test ./...
```

## Technologies

- Go
- PokéAPI
- HTTP and JSON
- Goroutines and mutexes
- Git
