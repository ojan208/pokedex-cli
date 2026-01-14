package main

import (
	"bufio"
	"fmt"
	pokecache "github.com/ojan208/pokedex/internal"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	c := Config{
		next:          "",
		prev:          "",
		ca:            pokecache.NewCache(5),
		caughtPokemon: map[string]Pokemon{},
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := cleanInput(scanner.Text())
		commands := getCommands()

		if len(input) < 1 {
			continue
		}

		if comm, ok := commands[input[0]]; ok {
			if len(input) < 2 {
				comm.callback(&c, "")
			} else {
				comm.callback(&c, input[1])
			}
		} else {
			fmt.Printf("Command %v not found\n", input[0])
		}
	}

}
