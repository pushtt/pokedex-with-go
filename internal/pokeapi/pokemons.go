package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

type simpleStats struct {
	Hp             int
	Attack         int
	Defense        int
	SpecialAttack  int
	SpecialDefense int
	Speed          int
}

type simpleType []string

type SimplePokemonInfo struct {
	Name   string
	Height int
	Weight int
	Stats  simpleStats
	Type   simpleType
}

func (c *PokeAPIClient) GetPokemon(pokemonName *string) (*SimplePokemonInfo, error) {
	if pokemonName == nil {
		return nil, fmt.Errorf("Not found any input for pokemon")
	}

	url := c.BaseURL + "/pokemon/" + *pokemonName

	// Return from cache if exists
	if v, ok := c.cache.Get(url); ok {
		var pokemonInfo SimplePokemonInfo
		err := json.Unmarshal(v, &pokemonInfo)
		if err != nil {
			return nil, fmt.Errorf("error unmarshalling cached data: %w", err)
		}

		return &pokemonInfo, nil
	}

	// Proceed with HTTP request if not in cache
	resp, err := c.HttpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error on HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var pokemon Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return nil, fmt.Errorf("error decoding JSON response: %w", err)
	}

	stats := simpleStats{}

	for _, s := range pokemon.Stats {
		if s.Stat.Name == "hp" {
			stats.Hp = s.BaseStat
		}
		if s.Stat.Name == "attack" {
			stats.Attack = s.BaseStat
		}
		if s.Stat.Name == "defense" {
			stats.Defense = s.BaseStat
		}
		if s.Stat.Name == "special-attack" {
			stats.SpecialAttack = s.BaseStat
		}
		if s.Stat.Name == "special-defense" {
			stats.SpecialDefense = s.BaseStat
		}
		if s.Stat.Name == "speed" {
			stats.Speed = s.BaseStat
		}
	}

	types := simpleType{}
	for _, t := range pokemon.Types {
		types = append(types, t.Type.Name)
	}

	pokemonInfo := SimplePokemonInfo{
		Name:   *pokemonName,
		Height: pokemon.Height,
		Weight: pokemon.Weight,
		Stats:  stats,
		Type:   types,
	}

	pokemonInfoBytes, err := json.Marshal(pokemonInfo)
	if err != nil {
		return nil, fmt.Errorf("Fail to marshal pokemon info")
	}
	c.cache.Add(url, pokemonInfoBytes)

	return &pokemonInfo, nil
}
