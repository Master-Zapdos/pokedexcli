package main

type config struct {
	commands map[string]cliCommand
	Next     string
	Previous string
}

func main() {
	config := config{}
	config.commands = map[string]cliCommand{ // Create mapping of the commands
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "It displays 20 areas of the Pokemon World, calling it again, shows the next 20",
			callback:    commandMap,
		},
		"bmap": {
			name:        "bmap",
			description: "It displays 20 areas of the Pokemon World, calling it again, shows the previous 20",
			callback:    commandBmap,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
	config.Next = "https://pokeapi.co/api/v2/location-area/"
	config.Previous = ""

	startRepl(&config)
}
