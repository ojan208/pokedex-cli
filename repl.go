package main

import (
	"encoding/json"
	"fmt"
	pokecache "github.com/ojan208/pokedex/internal"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"sort"
	"strings"
)

type cliCommand struct {
	name     string
	desc     string
	callback func(*Config, string) error
}

type Config struct {
	prev          string
	next          string
	ca            *pokecache.Cache
	caughtPokemon map[string]Pokemon
}

func getCommands() map[string]cliCommand {

	commands := map[string]cliCommand{
		"exit": {
			name:     "exit",
			desc:     "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name:     "help",
			desc:     "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name:     "map",
			desc:     "Displays the location area available. The result will be shown 20 items at a time. Use the command again to see the next page",
			callback: commandMap,
		},
		"mapb": {
			name:     "mapb",
			desc:     "Displays the location area available. This command will go to the previous page",
			callback: commandMapb,
		},
		"explore": {
			name:     "explore",
			desc:     "Displays the pokemons that are available in an area. Input an area name as a parameter to use",
			callback: commandExplore,
		},
		"catch": {
			name:     "catch",
			desc:     "Catch a certain pokemon. Input the name of the pokemon to catch them",
			callback: commandCatch,
		},
		"inspect": {
			name:     "inspect",
			desc:     "Check the description of the pokemon that you've caught",
			callback: commandInspect,
		},
		"pokedex": {
			name:     "pokedex",
			desc:     "Check your pokedex",
			callback: commandPokedex,
		},
	}

	return commands
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	result := strings.Fields(text)

	return result
}

func commandExit(c *Config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *Config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage: \n")

	commands := getCommands()
	keys := []string{}
	for key := range commands {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		fmt.Printf("%v: %v\n", commands[key].name, commands[key].desc)
	}

	fmt.Println()

	return nil
}

func commandMap(c *Config, param string) error {
	url := c.next
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	var data []byte
	if res, ok := c.ca.Get(url); ok {
		data = res
	} else {

		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("error fetching api: %v", err)
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("error invalid data: %v", err)
		}
	}

	var areaData MapAreas
	err := json.Unmarshal(data, &areaData)
	if err != nil {
		return err
	}

	for _, area := range areaData.Results {
		fmt.Println(area.Name)
	}

	c.next = areaData.Next
	c.prev = areaData.Prev

	return nil
}

func commandMapb(c *Config, param string) error {
	url := c.prev
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	var data []byte
	if res, ok := c.ca.Get(url); ok {
		data = res
	} else {

		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("error fetching api: %v", err)
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("error invalid data: %v", err)
		}
	}

	var areaData MapAreas
	err := json.Unmarshal(data, &areaData)
	if err != nil {
		return err
	}

	for _, area := range areaData.Results {
		fmt.Println(area.Name)
	}

	c.next = areaData.Next
	c.prev = areaData.Prev

	return nil
}

func commandExplore(c *Config, param string) error {
	if param == "" {
		fmt.Println("no area name provided")
		return fmt.Errorf("no area name provided")
	}

	url := "https://pokeapi.co/api/v2/location-area/" + param
	var apiData []byte
	if res, ok := c.ca.Get(url); ok {
		apiData = res
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("error fetching api: %v", err)
		}

		defer res.Body.Close()

		apiData, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("error reading response: %v", err)
		}
	}

	var pokemonData pokemonArea
	err := json.Unmarshal(apiData, &pokemonData)
	if err != nil {
		fmt.Printf("error %v %v\n", err, apiData)
		return fmt.Errorf("error reading response: %v", err)
	}

	fmt.Println("Exploring " + param + "...")
	fmt.Println("Found Pokemon: ")
	for _, poke := range pokemonData.Result {
		fmt.Printf("- %v\n", poke.Pokemon.Name)
	}

	c.ca.Add(url, apiData)

	return nil
}

func commandCatch(c *Config, param string) error {
	if param == "" {
		fmt.Println("There's no pokemon to catch")
		return fmt.Errorf("no pokemon provided")
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + param
	var apiData []byte
	if res, ok := c.ca.Get(url); ok {
		apiData = res
	} else {
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("error fetching API: %v", err)
		}
		defer res.Body.Close()

		apiData, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("error readinf response: %v", err)
		}
	}

	var pokemonData Pokemon
	err := json.Unmarshal(apiData, &pokemonData)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	c.ca.Add(url, apiData)

	fmt.Printf("Throwing a Pokeball at %s...\n", param)

	rollDice := rand.IntN(800)
	if pokemonData.BaseExp < rollDice {
		fmt.Println(param + " was caught!")
		c.caughtPokemon[param] = pokemonData
	} else {
		fmt.Println(param + " escaped!")
	}

	return nil
}

func commandInspect(c *Config, param string) error {
	if param == "" {
		return fmt.Errorf("no pokemon provided")
	}

	if poke, ok := c.caughtPokemon[param]; ok {
		fmt.Printf("Name: %s\n", poke.Name)
		fmt.Printf("Height: %d\n", poke.Height)
		fmt.Printf("Weight: %d\n", poke.Weight)
		fmt.Println("Stats: ")
		for _, stat := range poke.Stat {
			fmt.Printf("\t-%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, item := range poke.Types {
			fmt.Printf("\t-%s\n", item.Type.Name)
		}
	} else {
		fmt.Println("you have not caught this pokemon")
	}

	return nil
}

func commandPokedex(c *Config, param string) error {
	if len(c.caughtPokemon) == 0 {
		fmt.Println("You haven't catched any pokemon")
	} else {
		fmt.Println("Your pokedex:")
		for k, _ := range c.caughtPokemon {
			fmt.Printf(" -%s\n", k)
		}
	}
	return nil
}
