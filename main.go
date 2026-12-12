package main

type config struct {
	commands map[string]cliCommand
}

func main() {
	config := config{}
	config.commands = map[string]cliCommand{ // Create mapping of the commands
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

	startRepl(&config)
}
