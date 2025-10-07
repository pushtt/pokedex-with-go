package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *PokeAPIClient) ListLocations(pageURL *string) (*string, *string, error) {
	url := c.BaseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	// Return from cache if exists
	if v, ok := c.cache.Get(url); ok {
		var locationArea LocationArea
		err := json.Unmarshal(v, &locationArea)
		if err != nil {
			return nil, nil, fmt.Errorf("error unmarshalling cached data: %w", err)
		}
		for _, result := range locationArea.Results {
			fmt.Println(result.Name)
		}
		return locationArea.Previous, locationArea.Next, nil
	}

	// Proceed with HTTP request if not in cache
	resp, err := c.HttpClient.Get(url)
	if err != nil {
		return nil, nil, fmt.Errorf("error on HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("error reading response body: %w", err)
	}

	var locationArea LocationArea
	err = json.Unmarshal(body, &locationArea)
	if err != nil {
		return nil, nil, fmt.Errorf("error decoding JSON response: %w", err)
	}

	c.cache.Add(url, body)

	for _, result := range locationArea.Results {
		fmt.Println(result.Name)
	}
	return locationArea.Previous, locationArea.Next, nil
}

func (c *PokeAPIClient) ListPokemonAtLocation(location string) error {
	url := c.BaseURL + "/location-area/" + location

	if v, ok := c.cache.Get(url); ok {
		var locationDetails Location
		err := json.Unmarshal(v, &locationDetails)
		if err != nil {
			return fmt.Errorf("Error unmarshalling cached data: %w\n", err)
		}
		pokemonEncounters := locationDetails.PokemonEncounters
		fmt.Println("Found Pokemon:")
		for _, pokemon := range pokemonEncounters {
			fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
			return nil
		}
	}

	resp, err := c.HttpClient.Get(url)
	if err != nil {
		return fmt.Errorf("Error calling %s. Error: %w\n", url, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Not found location, %s\n", location)
	}

	fmt.Printf("Exploring %v...\n", location)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Error when reading the response body: %w\n", err)
	}
	var locationDetails Location
	err = json.Unmarshal(body, &locationDetails)
	if err != nil {
		return fmt.Errorf("Error decoding JSON response: %w\n, status %d\n", err, resp.StatusCode)
	}
	c.cache.Add(url, body)

	pokemonEncounters := locationDetails.PokemonEncounters
	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}
