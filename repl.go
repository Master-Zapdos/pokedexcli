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
	callback    func() error
}

var cliCommands map[string]cliCommand

func cleanInput(text string) []string {
	cleanList := []string{}
	lowered := strings.ToLower(text)
	cleanList = strings.Fields(lowered)

	return cleanList
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin) // Scans the standard input

	cliCommands = map[string]cliCommand{ // Create mapping of the commands
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}

	for {
		fmt.Print("Pokedex >")
		if scan := scanner.Scan(); scan {
			input := cleanInput(scanner.Text())
			if len(input) == 0 { // Ignore the scan if empty string
				continue
			}

			if cmd, ok := cliCommands[input[0]]; ok { // Call specified command
				cmd.callback()
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
