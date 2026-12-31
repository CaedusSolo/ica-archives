package main

import (
	"log"
	"path/filepath"
)

type LocationIndex struct {
	Parents  map[string]LocationDefinition `json:"parents"`
	Children map[string]LocationDefinition `json:"children"`
}

type LocationDefinition struct {
	Id                string
	DisplayNameLocKey string
	DescriptionLocKey string
	Properties        struct {
		ParentLocation          string
		ExcludeParentChallenges bool
		Order                   int
	}
}

func loadLocations(home string) LocationIndex {
	var locations LocationIndex
	if err := loadJSON(filepath.Join(home, "peacock", "static", "LocationsData.json"), &locations); err != nil {
		log.Printf("Cannot load locations: %v", err)
	}
	return locations
}

func (locations LocationIndex) parent(id string) string {
	if parent := locations.Children[id].Properties.ParentLocation; parent != "" {
		return parent
	}
	return id
}

func (locations LocationIndex) name(id string) string {
	definition, exists := locations.Parents[id]
	if !exists {
		definition = locations.Children[id]
	}
	if key := definition.DisplayNameLocKey; key != "" {
		if name := resolveLocalization(key); name != key {
			return name
		}
	}
	return formatLocationName(id)
}
