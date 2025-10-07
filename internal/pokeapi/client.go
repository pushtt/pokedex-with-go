package pokeapi

import (
	"net/http"

	"github.com/pushtt/pokedex-with-go/internal/pokecache"
)

type PokeAPIClient struct {
	HttpClient http.Client
	BaseURL    string
	cache      *pokecache.Cache
}

func NewClient(cache *pokecache.Cache) PokeAPIClient {
	return PokeAPIClient{
		HttpClient: http.Client{},
		BaseURL:    "https://pokeapi.co/api/v2",
		cache:      cache,
	}
}
