package config

import (
	"github.com/pushtt/pokedex-with-go/internal/pokeapi"
	"github.com/pushtt/pokedex-with-go/internal/pokecache"
)

type Config struct {
	Previous *string
	Next     *string
	Current  *string
	Pokedex  map[string]*pokeapi.SimplePokemonInfo
	Cache    pokecache.Cache
	Client   pokeapi.PokeAPIClient
}
