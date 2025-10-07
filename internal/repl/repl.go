package repl

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/pushtt/pokedex-with-go/internal/commands"
	"github.com/pushtt/pokedex-with-go/internal/config"
)

func StartREPL(cfg *config.Config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()
		input := reader.Text()
		if input == "" {
			fmt.Println("Try again. Please input something!")
			continue
		}

		if err := reader.Err(); err != nil {
			fmt.Printf("Something wrong when getting user input, %v", err)
			return
		}

		inputs := cleanInput(input)
		command := inputs[0]
		if len(inputs) > 1 {
			argsFirst := inputs[1]
			err := commands.HandleCommand(cfg, &argsFirst, command)
			if err != nil {
				fmt.Printf("Error: %v", err)
				continue
			}
		} else  {
			err := commands.HandleCommand(cfg, nil, command)
			if err != nil {
				fmt.Printf("Error: %v", err)
				continue
			}
		}
	}
}

func cleanInput(text string) []string {
	textSplit := strings.Fields(text)
	clean := []string{}

	for _, t := range textSplit {
		clean = append(clean, strings.ToLower(t))
	}
	return clean
}
