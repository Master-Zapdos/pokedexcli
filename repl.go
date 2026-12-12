package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	cleanList := []string{}
	lowered := strings.ToLower(text)
	cleanList = strings.Fields(lowered)

	return cleanList
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex >")
		if scan := scanner.Scan(); scan {
			input := cleanInput(scanner.Text())
			fmt.Printf("Your command was: %s\n", input[0])
		}
	}
}
