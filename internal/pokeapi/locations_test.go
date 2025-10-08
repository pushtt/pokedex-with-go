package pokeapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pushtt/pokedex-with-go/internal/pokecache"
)

func TestListPokemonAtLocation(t *testing.T) {
	// 1. Setup Mock Server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// We only expect requests for this specific location
		if r.URL.Path != "/location-area/test-location" {
			t.Errorf("Expected to request 'location-area/test-location', got %s", r.URL.Path)
		}

		// Respond with a sample JSON payload
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{
			"pokemon_encounters": [
				{
					"pokemon": {
						"name": "weedle"
					}
				},
				{
					"pokemon": {
						"name": "pidgey"
					}
				}
			]
		}`)
	}))
	defer mockServer.Close()

	// 2. Configure the client to use the mock server
	client := PokeAPIClient{
		BaseURL:    mockServer.URL,
		HttpClient: *http.DefaultClient,
		// Use a fresh cache for each test to ensure isolation
		cache: pokecache.NewCache(5 * time.Minute),
	}

	// 3. Call the function being tested
	location := "test-location"
	err := client.ListPokemonAtLocation(location)

	// 4. Assert the results
	if err != nil {
		t.Errorf("Expected no error, but got: %v", err)
	}
}

func TestListPokemonAtLocation_NotFound(t *testing.T) {
	// 1. Setup Mock Server to return a 404
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, "Not Found")
	}))
	defer mockServer.Close()

	// 2. Configure the client
	client := PokeAPIClient{
		BaseURL:    mockServer.URL,
		HttpClient: *http.DefaultClient,
		cache:      pokecache.NewCache(5 * time.Minute),
	}

	// 3. Call the function
	location := "non-existent-location"
	err := client.ListPokemonAtLocation(location)

	// 4. Assert that we got an error
	if err == nil {
		t.Error("Expected an error for status 404, but got nil")
	}
}