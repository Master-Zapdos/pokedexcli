package main

import (
	"strings"
)

func cleanInput(text string) []string {
	cleanList := []string{}
	lowered := strings.ToLower(text)
	cleanList = strings.Fields(lowered)

	return cleanList
}
