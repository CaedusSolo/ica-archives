package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
)

func loadJSON(path string, destination any) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	err = json.Unmarshal(content, destination)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}

	return nil
}
