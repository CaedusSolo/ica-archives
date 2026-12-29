package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"regexp"
	"strings"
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

var listItemBoundary = regexp.MustCompile(`</li>\s*<li>`)

func stripListTags(desc string) string {
	desc = listItemBoundary.ReplaceAllString(desc, "; ")
	desc = strings.ReplaceAll(desc, "<li>", "")
	desc = strings.ReplaceAll(desc, "</li>", " ")

	return strings.TrimSpace(desc)
}
