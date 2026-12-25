package main

import (
  "fmt"
  "net/http"
  "encoding/json"
  "time"
  "io"
  "bytes"
  "github.com/wobblygooseberry/pokedexcli/internal/pokecache"
)
type InnerResponse struct {
	Name string `json:"name"`
}

type EncounterResponse struct {
	Pokemon InnerResponse `json:"pokemon"`
}

type LocationResponse struct {
	Encounter []EncounterResponse `json:"pokemon_encounters"`
}


type PokemonResponse struct {
	Name string `json:"name"`
	BaseEXP int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		BaseSTAT int `json:"base_stat"`
		Stat InnerResponse `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type InnerResponse `json:"type"`
	} `json:"types"`
}

type PokeLocationResponse struct {
	Result []InnerResponse `json:"results"`
	Next *string `json:"next"`
	Prev *string `json:"previous"`
}

var in = 10 * time.Minute
var cache = pokecache.NewCache(in)

func fetchMap(url *string) (PokeLocationResponse, error) {
	retrieve, found := cache.Get(*url)
	if !found {
		res, err := http.Get(*url)
		if err != nil {
			return PokeLocationResponse{}, fmt.Errorf("Error creating request")
		}

		defer res.Body.Close()

		var locs PokeLocationResponse
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return PokeLocationResponse{}, fmt.Errorf("Unsuccessful request")
		}
		b, er := io.ReadAll(res.Body)
		if er != nil {
			return PokeLocationResponse{}, fmt.Errorf("Error creating bytes")
		}
		
		json_decoder := json.NewDecoder(bytes.NewReader(b))

		if e := json_decoder.Decode(&locs); e != nil {
			return locs, e
		}

		cache.Add(*url, b)
		return locs, nil
	}
	var locs PokeLocationResponse
	json_decoder := json.NewDecoder(bytes.NewReader(retrieve))

	if e := json_decoder.Decode(&locs); e != nil {
		return locs, e
	}

	return locs, nil
}

func fetchLocation(area string) (LocationResponse, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + area + "/"
	retrieve, found := cache.Get(url)
	if !found {
		res, err := http.Get(url)
		if err != nil {
			return LocationResponse{}, fmt.Errorf("Error creating request")
		}

		defer res.Body.Close()

		var poke LocationResponse
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return LocationResponse{}, fmt.Errorf("Unsuccessful request")
		}
		b, er := io.ReadAll(res.Body)
		if er != nil {
			return LocationResponse{}, fmt.Errorf("Error creating bytes")
		}

		json_decoder := json.NewDecoder(bytes.NewReader(b))

		if e := json_decoder.Decode(&poke); e != nil {
			return poke, e
		}

		cache.Add(url, b)
		return poke, nil
	}

	var poke LocationResponse
	json_decoder := json.NewDecoder(bytes.NewReader(retrieve))

	if e := json_decoder.Decode(&poke); e != nil {
		return poke, e
	}

	return poke, nil
}

func fetchPokemon(name string) (PokemonResponse, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + name + "/"
	retrieve, found := cache.Get(url)
	if !found {
		res, err := http.Get(url)
		if err != nil {
			return PokemonResponse{}, fmt.Errorf("Error creating request")
		}
		defer res.Body.Close()

		var pokemon_name PokemonResponse
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return PokemonResponse{}, fmt.Errorf("Unsuccessful request")
		}

		b, er := io.ReadAll(res.Body)
		if er != nil {
			return PokemonResponse{}, fmt.Errorf("Error creating bytes")
		}
		
		json_decoder := json.NewDecoder(bytes.NewReader(b))
		if e := json_decoder.Decode(&pokemon_name); e != nil {
			return pokemon_name, nil
		}
		cache.Add(url, b)
		return pokemon_name, nil
	}

	var pokemon_name PokemonResponse
	json_decoder := json.NewDecoder(bytes.NewReader(retrieve))

	if e := json_decoder.Decode(&pokemon_name); e != nil {
		return pokemon_name, nil
	}
	
	return pokemon_name, nil
}


