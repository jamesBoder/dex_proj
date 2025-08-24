package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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
		return cleaned[:1]
	}

}

func main() {

	// wait for user input using bufio.NewScanner
	fmt.Println("Enter text:")
	scanner := bufio.NewScanner(os.Stdin)

	// start REPL loop
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			input := scanner.Text()
			cleaned := cleanInput(input)
			if len(cleaned) > 0 {
				fmt.Println("Your command was:", cleaned[0])
			} else {
				fmt.Println("No command entered")
			}
		}
	}

}
