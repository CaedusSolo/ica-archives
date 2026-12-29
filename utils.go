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
	desc = strings.ReplaceAll(desc, "<li>", "")
	desc = strings.ReplaceAll(desc, "</li>", " ")

	return strings.TrimSpace(desc)
}

// The Classics lists challenge names rather than sentences. Separate unfinished
// items without adding punctuation after the final item or after a period.
func stripClassicsListTags(desc string) string {
	items := listItemBoundary.Split(desc, -1)
	for i := 0; i < len(items)-1; i++ {
		items[i] = strings.TrimSpace(items[i])
		text := items[i]
		if start := strings.LastIndex(text, "<li>"); start >= 0 {
			text = strings.TrimSpace(text[start+len("<li>"):])
		}
		if text != "" && !strings.HasSuffix(text, ".") && !strings.HasSuffix(text, ";") {
			items[i] += ";"
		}
	}
	return stripListTags(strings.Join(items, " "))
}
