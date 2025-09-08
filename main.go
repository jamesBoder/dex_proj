package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jamesBoder/dex_proj/internal/pokeapi"
	"github.com/jamesBoder/dex_proj/internal/pokecache"
)

// Create a registry of commands
type cliCommand struct {
	name        string
	description string
	callback    func(cfg *Config) error
}

// Init the command map
var command map[string]cliCommand

func cleanInput(text string) []string {
	// declare empty slice of string
	var cleaned []string

	// lower case text and trim leading/trailing whitespace
	cleanText := strings.ToLower(strings.TrimSpace(text))

	// split text based on whitespace
	words := strings.Fields(cleanText)

	//append words to cleaned slice
	cleaned = append(cleaned, words...)

	// if cleaned is empty, return empty slice
	if len(cleaned) == 0 {
		return []string{}
	} else {
		return cleaned
	}

}

// Add a callback for the exit command to exit the REPL
func commandExit(cfg *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil // This line is unreachable, but required for the function signature
}

// Add a help command to list all available commands
func commandHelp(cfg *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, cmd := range command {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	return nil
}

// Add map command. It displays the names of location areas in the Pokedex using the PokeAPI
func commandMap(cfg *Config) error {
	names, err := fetchLocationAreas(cfg, cfg.c)
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Println(name)
	}

	return nil
}

func commandMapBack(cfg *Config) error {
	if cfg.prevPageURL == nil {
		fmt.Println("you're are on the first page")
		return nil
	}
	// temporarily navigate to prev

	cfg.nextPageURL = cfg.prevPageURL
	names, err := fetchLocationAreas(cfg, cfg.c)

	if err != nil {
		return err
	}
	for _, n := range names {
		fmt.Println(n)
	}
	return nil
}

// Use PokeAPI area endpoint to get a list of location areas in the Pokedex
func fetchLocationAreas(cfg *Config, c *pokecache.Cache) ([]string, error) {

	// define the endpoint URL
	url := "https://pokeapi.co/api/v2/location-area/"

	// If cfg.nextPageURL is not nil, set url to *cfg.nextPageURL
	if cfg.nextPageURL != nil {
		url = *cfg.nextPageURL
	}

	// Check if the data is in the cache
	if data, found := c.Get(url); found {
		// If found, unmarshal the data and return
		var locationResponse pokeapi.PokeAPILocationResponse
		err := json.Unmarshal(data, &locationResponse)
		if err != nil {
			return nil, err
		}
		cfg.nextPageURL = locationResponse.Next
		cfg.prevPageURL = locationResponse.Previous

		var locationNames []string
		for _, loc := range locationResponse.Results {
			locationNames = append(locationNames, loc.Name)
		}
		return locationNames, nil
	}

	// make a GET request to the PokeAPI area endpoint
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	// read resp.Body into a byte slice using io.ReadCloser
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Store the data in the cache
	c.Add(url, data)

	// unmarshal the byte slice into a PokeAPILocationResponse struct
	var locationResponse pokeapi.PokeAPILocationResponse
	err = json.Unmarshal(data, &locationResponse)
	if err != nil {
		return nil, err
	}

	cfg.nextPageURL = locationResponse.Next
	cfg.prevPageURL = locationResponse.Previous

	// extract the names of the location areas from the response
	var locationNames []string
	for _, location := range locationResponse.Results {
		locationNames = append(locationNames, location.Name)
	}

	return locationNames, nil
}

// add a explore command to see list of pokemon in a location area.
func commandExplore(area_name string, cfg *Config) error {
	// define the endpoint URL
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", area_name)

	// Check if the data is in the cache. if not found, make a GET request to the PokeAPI area endpoint
	if data, found := cfg.c.Get(url); found {
		// If found, unmarshal the data and return
		var areaResponse pokeapi.PokeAPILocationAreaResponse
		err := json.Unmarshal(data, &areaResponse)
		if err != nil {
			return err
		}
		fmt.Printf("Pokemon in area %s:\n", area_name)
		for _, encounter := range areaResponse.PokemonEncounters {
			fmt.Println(encounter.Pokemon.Name)
		}
		return nil
	} else {
		// make a GET request to the PokeAPI area endpoint
		resp, err := http.Get(url)
		if err != nil {
			return err
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %s", resp.Status)
		}

		// read resp.Body into a byte slice using io.ReadCloser
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		// Store the data in the cache
		cfg.c.Add(url, data)

		// unmarshal the byte slice into a PokeAPILocationAreaResponse struct
		var areaResponse pokeapi.PokeAPILocationAreaResponse
		err = json.Unmarshal(data, &areaResponse)
		if err != nil {
			return err
		}

		fmt.Printf("Pokemon in area %s:\n", area_name)
		for _, encounter := range areaResponse.PokemonEncounters {
			fmt.Println(encounter.Pokemon.Name)
		}
		return nil
	}
}

// Add a catch Pokemon command. Takes name of Pokemon as argument
func commandCatch(name string, cfg *Config) error {
	// define the endpoint URL
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", name)

	// Print message saying you're trying to catch the pokemon
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	// Simulate a short delay
	time.Sleep(2 * time.Second)

	// make a GET request to the PokeAPI area endpoint
	resp, err := http.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	// read resp.Body into a byte slice using io.ReadCloser
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// unmarshal the byte slice into a PokeAPILocationAreaResponse struct
	var pokemonResponse pokeapi.Pokemon
	err = json.Unmarshal(data, &pokemonResponse)
	if err != nil {
		return err
	}

	// Use rand.Intn(pokemonResponse.BaseExperience) to determine if the catch is successful
	// If the random number is greater than half the base_experience, the catch is successful
	// Otherwise, the catch fails
	// Print a message indicating whether the catch was successful or not
	// If successful, print "You caught [pokemon name]!"
	// If failed, print "[pokemon name] escaped!"

	rand.Seed(time.Now().UnixNano())

	catchSuccess := rand.Intn(pokemonResponse.BaseExperience)

	if catchSuccess > (pokemonResponse.BaseExperience / 2) {
		fmt.Printf("%s was caught!\n", name)
		// Add Pokemon to the Pokedex
		cfg.Pokedex[pokemonResponse.Name] = pokemonResponse
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

// Add an Inspect command to view details of a caught Pokemon
func commandInspect(name string, cfg *Config) error {
	if pokemon, exists := cfg.Pokedex[name]; exists {
		fmt.Printf("Name: %s\n", name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		// Print pokemon.Stats
		fmt.Println("Stats:")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		// Print pokemon.Types
		fmt.Println("Types:")
		for _, t := range pokemon.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}

	} else {
		fmt.Printf("you have not caught that pokemon\n")
	}
	return nil
}

// Add a pokedex command. It takes no arguments but prints a list of all the names of the caught pokemon
// along with their base experience
func commandPokedex(cfg *Config) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("You have not caught any pokemon yet.")
		return nil
	}
	fmt.Println("Caught Pokemon:")
	for name, pokemon := range cfg.Pokedex {
		fmt.Printf("- %s (Base Experience: %d)\n", name, pokemon.BaseExperience)
	}
	return nil
}

type Config struct {
	nextPageURL *string
	prevPageURL *string
	c           *pokecache.Cache
	Pokedex     map[string]pokeapi.Pokemon
}

// Initialize the command map in an init function
func init() {
	command = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "List the next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List the previous 20 location areas",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "List the pokemon in a location area",
			callback:    nil, // special handling in main loop
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempt to catch a pokemon by name",
			callback:    nil, // special handling in main loop
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "View details of a caught pokemon",
			callback:    nil, // special handling in main loop
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught pokemon",
			callback:    nil,
		},
	}
}

func main() {

	// wait for user input using bufio.NewScanner
	fmt.Println()
	scanner := bufio.NewScanner(os.Stdin)

	// create a new config struct
	cfg := &Config{
		c:       pokecache.NewCache(5 * time.Minute),
		Pokedex: make(map[string]pokeapi.Pokemon),
	}

	// Create a new cache with a duration of 5 minutes
	cfg.c = pokecache.NewCache(5 * time.Second)

	// start REPL loop
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			input := scanner.Text()
			cleaned := cleanInput(input)
			if len(cleaned) > 0 {
				// Handle explore command specially
				if len(cleaned) >= 2 && cleaned[0] == "explore" {
					// We have an explore command with an area name
					area_name := cleaned[1]
					err := commandExplore(area_name, cfg)
					if err != nil {
						fmt.Println("Error:", err)
					}
					continue // Skip the normal command processing
				}

				// Handle catch command specially
				if len(cleaned) >= 2 && cleaned[0] == "catch" {
					pokemon_name := cleaned[1]
					err := commandCatch(pokemon_name, cfg)
					if err != nil {
						fmt.Println("Error:", err)
					}
					continue
				}

				// Handle inspect command specially
				if len(cleaned) >= 2 && cleaned[0] == "inspect" {
					pokemon_name := cleaned[1]
					err := commandInspect(pokemon_name, cfg)
					if err != nil {
						fmt.Println("Error:", err)
					}
					continue
				}

				// Handle pokedex command specially
				if len(cleaned) == 1 && cleaned[0] == "pokedex" {
					err := commandPokedex(cfg)
					if err != nil {
						fmt.Println("Error:", err)
					}
					continue
				}

				// if command exists in map, call the callback function
				if cmd, ok := command[cleaned[0]]; ok {
					err := cmd.callback(cfg)
					if err != nil {
						fmt.Println("Error:", err)
					}
				} else {
					fmt.Println("Unknown command")
				}
			}
		}
	}
}
