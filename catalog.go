package main

import (
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"strings"
)

type Catalog struct {
	Challenges map[string]ChallengeItem
	Contracts  map[string]MissionMetadata
	Locations  LocationIndex
	Masteries  map[string]MasteryFile
}

func loadCatalog(home string) Catalog {
	catalog := Catalog{
		Challenges: loadChallenges(home), Contracts: loadMissions(home),
		Locations: loadLocations(home), Masteries: loadMasteries(home),
	}
	catalog.index()
	return catalog
}

// Packages declare their supported games. Untagged legacy packages are not
// guessed to be H3 packages; that could overwrite a current challenge by ID.
func supportsH3(versions []string) bool { return slices.Contains(versions, "h3") }

func walkData(root string, visit func(string)) {
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("Cannot access %s: %v", path, err)
			return nil
		}
		if !entry.IsDir() {
			visit(path)
		}
		return nil
	})
	if err != nil {
		log.Printf("Cannot scan %s: %v", root, err)
	}
}

func (catalog *Catalog) index() {
	for id, challenge := range catalog.Challenges {
		if challenge.Type == "global" {
			challenge.Location = "Global"
		} else {
			if challenge.ParentLocationId != "" {
				challenge.DestinationId = challenge.ParentLocationId
			}
			if challenge.DestinationId == "" || strings.HasPrefix(challenge.DestinationId, "GLOBAL_") {
				challenge.DestinationId = catalog.Locations.parent(challenge.LocationId)
			}
			challenge.Location = catalog.Locations.name(challenge.DestinationId)
		}
		challenge.Modes = challengeModes(challenge, catalog.Contracts, catalog.Locations)
		catalog.Challenges[id] = challenge
	}
	// Character names identify the rifle tracks without guessing which one was used.
	for _, contract := range catalog.Contracts {
		if contract.Type != "sniper" {
			continue
		}
		parent := catalog.Locations.parent(contract.Location)
		mastery, exists := catalog.Masteries[parent]
		if !exists {
			continue
		}
		for i := range mastery.SubPackages {
			for _, setup := range contract.CharacterSetup {
				for _, character := range setup.Characters {
					if slices.Contains(character.MandatoryLoadout, mastery.SubPackages[i].Id) {
						mastery.SubPackages[i].Label = character.Name
					}
				}
			}
		}
		catalog.Masteries[parent] = mastery
	}
}
