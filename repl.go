package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func cleanInput(text string) []string {
	cleanList := []string{}
	lowered := strings.ToLower(text)
	cleanList = strings.Fields(lowered)

	return cleanList
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin) // Scans the standard input

	cliCommands := cfg.commands

	for {
		fmt.Print("Pokedex >")
		if scan := scanner.Scan(); scan {
			input := cleanInput(scanner.Text())
			if len(input) == 0 { // Ignore the scan if empty string
				continue
			}

			if cmd, ok := cliCommands[input[0]]; ok { // Call specified command
				if err := cmd.callback(cfg); err != nil {
					fmt.Errorf("%s error: %v", cmd.name, err)
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
