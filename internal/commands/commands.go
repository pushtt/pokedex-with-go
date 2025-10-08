package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/pushtt/pokedex-with-go/internal/config"
	"github.com/pushtt/pokedex-with-go/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config.Config, location *string) error
}

func HandleCommand(cfg *config.Config, location *string, input string) error {
	command, ok := getCommands(cfg, location)[input]

	if !ok {
		return errors.New("Command not found!. Try again please. You can refer `help` for available commands\n")
	}
	return command.callback(cfg, location)
}
func getCommands(cfg *config.Config, location *string) map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display list of commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "List locations in Pokemon",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List previous locations in Pokemon",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore pokemons in the area",
			callback:    explore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon in the area",
			callback:    catch,
		},
		"inspect": {
			name:        "inspect",
			description: "Insepct a pokemon in Pokedex",
			callback:    inspect,
		},
	}
}

func commandHelp(cfg *config.Config, location *string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	for _, cmd := range getCommands(cfg, location) {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

func commandExit(cfg *config.Config, location *string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(cfg *config.Config, location *string) error {
	locationURL := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != nil {
		locationURL = *cfg.Next
	}
	var err error
	cfg.Current = &locationURL
	cfg.Previous, cfg.Next, _ = cfg.Client.ListLocations(&locationURL)
	return err
}

func commandMapB(cfg *config.Config, location *string) error {
	locationURL := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Previous != nil {
		locationURL = *cfg.Previous
	}
	var err error
	cfg.Current = &locationURL
	cfg.Previous, cfg.Next, err = cfg.Client.ListLocations(&locationURL)
	return err

}

func explore(cfg *config.Config, location *string) error {
	if location == nil {
		return errors.New("explore command must be followed by a location name\n")
	}
	locationURL := "https://pokeapi.co/api/v2/location-area/" + *location
	cfg.Current = &locationURL
	err := cfg.Client.ListPokemonAtLocation(*location)
	return err
}

func catch(cfg *config.Config, pokemon *string) error {
	if pokemon == nil {
		return fmt.Errorf("No pokemon to catch!\n")
	}
	if cfg.Current == nil {
		return fmt.Errorf("You are not visiting any locations!\n")
	}

	currentCache, _ := cfg.Cache.Get(*cfg.Current)
	var locationDetails pokeapi.Location
	err := json.Unmarshal(currentCache, &locationDetails)
	if err != nil {
		fmt.Errorf("Something wrong when decoding json %v", err)
	}
	pokemonSets := make(map[string]struct{})

	for _, pe := range locationDetails.PokemonEncounters {
		pokemonSets[pe.Pokemon.Name] = struct{}{}
	}

	if _, ok := pokemonSets[*pokemon]; !ok {
		return fmt.Errorf("I don't see your pokemon!")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", *pokemon)
	// Get pokemon info
	pokemonInfo, err := cfg.Client.GetPokemon(pokemon)
	if err != nil {
		fmt.Errorf("Who is this pokemon %v\n", err)
	}
	// TODO: Add the probability to catch a pokemon based on their stats

	fmt.Printf("%s was caught!\n", *pokemon)
	cfg.Pokedex[*pokemon] = pokemonInfo
	fmt.Printf("This is your %d pokemon!\n", len(cfg.Pokedex))

	return nil
}


func inspect(cfg *config.Config, pokemon *string) error {
	if pokemon == nil {
		return fmt.Errorf("No pokemon to inspect!\n")
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + *pokemon
	if p, ok := cfg.Cache.Get(url); ok {
		var pokemonInfo pokeapi.SimplePokemonInfo
		json.Unmarshal(p, &pokemonInfo)

		fmt.Println("Name: ", pokemonInfo.Name)
		fmt.Println("Height: ", pokemonInfo.Height)
		fmt.Println("Weight: ", pokemonInfo.Weight)
		fmt.Println("Stats:")
		fmt.Println(" - hp:", pokemonInfo.Stats.Hp)
		fmt.Println(" - attack:", pokemonInfo.Stats.Attack)
		fmt.Println(" - defense:", pokemonInfo.Stats.Defense)
		fmt.Println(" - special-attack:", pokemonInfo.Stats.SpecialAttack)
		fmt.Println(" - special-defense:", pokemonInfo.Stats.SpecialDefense)
		fmt.Println(" - speed:", pokemonInfo.Stats.Speed)
		fmt.Println("Types:")
		for _, t := range pokemonInfo.Type {
			fmt.Println("- ",t)
		}
		return nil
	}

	return fmt.Errorf("You haven't caught this pokemon yet!\n")

}
