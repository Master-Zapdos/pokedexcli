package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func commandBmap(cfg *config) error {
	url := cfg.Previous
	if url == "" {
		fmt.Println("you're on the first page")
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return errors.New(res.Status)
	}

	requestBody := struct { // Strucutre of the json
		Count    int
		Next     string
		Previous string
		Results  []struct {
			Name string
			Url  string
		}
	}{}

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&requestBody); err != nil {
		return err
	}

	cfg.Previous = requestBody.Previous // Update the next page and the previous page
	cfg.Next = requestBody.Next

	for _, result := range requestBody.Results { // Print the names of the cities
		fmt.Println(result.Name)
	}

	return nil
}
