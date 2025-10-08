package main

import (
	"time"

	"github.com/pushtt/pokedex-with-go/internal/config"
	"github.com/pushtt/pokedex-with-go/internal/pokeapi"
	"github.com/pushtt/pokedex-with-go/internal/pokecache"
	"github.com/pushtt/pokedex-with-go/internal/repl"
)

func main() {
	const cacheInterval = 60 * time.Second
	cache := pokecache.NewCache(cacheInterval)
	config := config.Config{
		Previous: nil,
		Next:     nil,
		Current:  nil,
		Pokedex:  make(map[string]*pokeapi.SimplePokemonInfo),
		Client:   pokeapi.NewClient(cache),
		Cache:    *cache,
	}
	repl.StartREPL(&config)
}
