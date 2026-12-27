package main

import (
	"fmt"
	"log"
	"path/filepath"
)

// Peacock defaults to 20 when a mastery package omits MaxLevel.
const defaultMasteryMaxLevel = 20

func loadMasteries(home string) map[string]MasteryFile {
	lookup := make(map[string]MasteryFile)
	paths, err := filepath.Glob(filepath.Join(home, "peacock", "contractdata", "*", "_*_MASTERY.json"))
	if err != nil {
		log.Printf("Cannot search for mastery files: %v", err)
		return lookup
	}

	for _, path := range paths {
		// Only load the destination package, excluding legacy and H2 variants.
		destination := filepath.Base(filepath.Dir(path))
		if filepath.Base(path) != "_"+destination+"_MASTERY.json" {
			continue
		}
		mastery, err := loadMasteryFile(path)
		if err != nil {
			log.Printf("Cannot load mastery file: %v", err)
			continue
		}
		lookup[mastery.LocationId] = mastery
	}

	return lookup
}

func loadMasteryFile(path string) (MasteryFile, error) {
	var mastery MasteryFile
	if err := loadJSON(path, &mastery); err != nil {
		return mastery, err
	}
	if mastery.LocationId == "" || mastery.MaxLevel < 0 {
		return mastery, fmt.Errorf("invalid location or maximum mastery level in %s", path)
	}
	if mastery.MaxLevel == 0 {
		mastery.MaxLevel = defaultMasteryMaxLevel
	}
	return mastery, nil
}

func formatMasteryProgress(challenge ChallengeItem, progression PlayerProgression, masteries map[string]MasteryFile) string {
	if challenge.Type == "global" {
		return "N/A"
	}

	// Prefer the parent destination; LocationId can identify a mission variant.
	for _, location_id := range []string{challenge.ParentLocationId, challenge.DestinationId, challenge.LocationId} {
		mastery, exists := masteries[location_id]
		if !exists {
			continue
		}
		current, exists := progression.Locations[location_id]
		if !exists || current.Level < 1 {
			return "Unknown"
		}
		return fmt.Sprintf("%d/%d", current.Level, mastery.MaxLevel)
	}
	return "Unknown"
}
