package main

import (
	"errors"
	"fmt"
	"hash/crc32"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Peacock adds and overrides strings outside the game's hashed export.
// Load them before the catalog so mission titles and challenge text share
// the same translation source in every view.
func loadLocalization(home, basePath string) (map[uint32]string, error) {
	file, err := loadLocalizationFile(basePath)
	if err != nil {
		return nil, err
	}
	lookup := buildLocalizationLookup(file)
	var locale struct {
		English map[string]string `json:"english"`
	}
	path := filepath.Join(home, "peacock", "resources", "locale.json")
	if err := loadJSON(path, &locale); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("Cannot load Peacock localization: %v", err)
		}
		return lookup, nil
	}
	for key, value := range locale.English {
		if strings.TrimSpace(value) != "" {
			lookup[crc32.ChecksumIEEE([]byte(key))] = value
		}
	}
	return lookup, nil
}

func loadLocalizationFile(path string) (LocalizationFile, error) {
	var localizationFile LocalizationFile

	if err := loadJSON(path, &localizationFile); err != nil {
		return localizationFile, err
	}

	if len(localizationFile.Data) == 0 {
		return localizationFile, fmt.Errorf("No localization entries found in %s", path)
	}

	return localizationFile, nil
}

func buildLocalizationLookup(file LocalizationFile) map[uint32]string {
	lookup := make(map[uint32]string, len(file.Data))

	for _, entry := range file.Data {
		lookup[entry.Hash] = entry.Text
	}

	return lookup
}

func resolveLocalization(rawName string) string {
	hash := crc32.ChecksumIEEE([]byte(rawName))

	name, exists := localization_lookup[hash]

	if !exists {
		return rawName
	}

	return name
}

// Show the original text when a translation is missing. Use placeholders only
// when the source itself has no text to display.
func displayLocalization(raw, fallback string) string {
	text := resolveLocalization(raw)
	if strings.TrimSpace(text) != "" {
		return text
	}
	if strings.TrimSpace(raw) != "" {
		return raw
	}
	return fallback
}

func challengeDisplayName(challenge ChallengeItem) string {
	fallback := "Name unavailable"
	if challenge.Id != "" {
		fallback += " (" + challenge.Id + ")"
	}
	if challenge.Name == "" && challenge.Id != "" {
		return challenge.Id
	}
	return displayLocalization(challenge.Name, fallback)
}

func challengeDisplayDescription(challenge ChallengeItem) string {
	description := displayLocalization(challenge.Description, "Description unavailable.")
	if strings.EqualFold(strings.TrimSpace(challengeDisplayName(challenge)), "The Classics") {
		return stripClassicsListTags(description)
	}
	return stripListTags(description)
}

func missionDisplayTitle(mission MissionMetadata) string {
	fallback := "Mission name unavailable"
	if mission.Id != "" {
		fallback += " (" + mission.Id + ")"
	}
	return displayLocalization(mission.Title, fallback)
}

func formatLocationName(rawLocation string) string {
	if name, exists := location_lookup[rawLocation]; exists {
		return name
	}

	return rawLocation
}
