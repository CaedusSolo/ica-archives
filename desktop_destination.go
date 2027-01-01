package main

import (
	"cmp"
	"html"
	"regexp"
	"slices"
	"strings"
)

var destinationBreaks = regexp.MustCompile(`(?i)<br\s*/?>|</?p\s*>`)
var destinationTags = regexp.MustCompile(`<[^>]*>`)

// Follow the game's campaign order, then Sniper Assassin, then the tutorial
// and Freelancer destinations. Unknown locations and global challenges go last.
func sortDesktopDestinations(destinations []DesktopDestination, locations LocationIndex) {
	group := func(destination DesktopDestination) int {
		if destination.Global {
			return 4
		}
		switch destination.ID {
		case "LOCATION_PARENT_AUSTRIA", "LOCATION_PARENT_SALTY", "LOCATION_PARENT_CAGED":
			return 1
		case "LOCATION_PARENT_ICA_FACILITY", "LOCATION_PARENT_SNUG":
			return 2
		}
		if locations.Parents[destination.ID].Properties.Order > 0 {
			return 0
		}
		return 3
	}
	slices.SortFunc(destinations, func(a, b DesktopDestination) int {
		if order := cmp.Compare(group(a), group(b)); order != 0 {
			return order
		}
		if group(a) < 3 {
			if order := cmp.Compare(locations.Parents[a.ID].Properties.Order, locations.Parents[b.ID].Properties.Order); order != 0 {
				return order
			}
		}
		if order := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func destinationDescription(raw string) string {
	text := destinationBreaks.ReplaceAllString(resolveLocalization(raw), "\n")
	return strings.TrimSpace(html.UnescapeString(destinationTags.ReplaceAllString(text, "")))
}

func desktopDestination(stats DestinationCategoryStatistics, catalog Catalog, progression PlayerProgression) DesktopDestination {
	destination := DesktopDestination{DestinationCategoryStatistics: stats, DisplayTitle: stats.Name, MasteryTracks: []DesktopMasteryTrack{}}
	if stats.Global || stats.ID == "" {
		return destination
	}
	definition := catalog.Locations.Parents[stats.ID]
	// City and country keys are the game's companions to the location NAME key.
	base := strings.TrimSuffix(definition.DisplayNameLocKey, "_NAME")
	if base != "" {
		if city := resolveLocalization(base + "_CITY"); city != base+"_CITY" && city != "" {
			destination.DisplayTitle = city
		}
		if country := resolveLocalization(base + "_COUNTRY"); country != base+"_COUNTRY" {
			destination.Country = country
		}
	}
	if destination.DisplayTitle == stats.Name {
		if title, country, ok := strings.Cut(stats.Name, ", "); ok {
			destination.DisplayTitle = title
			if destination.Country == "" {
				destination.Country = country
			}
		}
	}

	// Prefer main missions over flashbacks such as Holiday Hoarders, then use
	// sublocation order and ID. Never select creation templates or elusive targets.
	missions := []MissionMetadata{}
	for _, mission := range catalog.Contracts {
		if catalog.Locations.parent(mission.Location) != stats.ID {
			continue
		}
		switch mission.Type {
		case "mission", "sniper", "tutorial", "campaign", "flashback":
			missions = append(missions, mission)
		}
	}
	slices.SortFunc(missions, func(a, b MissionMetadata) int {
		if a.Type == "flashback" && b.Type != "flashback" {
			return 1
		}
		if b.Type == "flashback" && a.Type != "flashback" {
			return -1
		}
		if order := cmp.Compare(catalog.Locations.Children[a.Location].Properties.Order, catalog.Locations.Children[b.Location].Properties.Order); order != 0 {
			return order
		}
		return cmp.Compare(a.Id, b.Id)
	})
	if len(missions) > 0 {
		destination.Mission = missionDisplayTitle(missions[0])
		destination.Description = destinationDescription(missions[0].Description)
		if destination.Description != "" {
			destination.DescriptionSource = "Mission briefing"
		}
	}
	if definition.DescriptionLocKey != "" {
		destination.Description = destinationDescription(definition.DescriptionLocKey)
		destination.DescriptionSource = "Location overview"
	}

	destination.Mastery = formatMasteryProgress(ChallengeItem{ParentLocationId: stats.ID}, progression, catalog.Masteries)
	mastery, exists := catalog.Masteries[stats.ID]
	if !exists {
		return destination
	}
	current := progression.Locations[stats.ID]
	if len(mastery.SubPackages) == 0 {
		destination.MasteryTracks = append(destination.MasteryTracks, DesktopMasteryTrack{ID: stats.ID, Label: "Destination mastery", Level: current.Level, MaxLevel: mastery.MaxLevel, XP: current.Xp, Known: current.Level > 0})
	} else {
		for _, sub := range mastery.SubPackages {
			level := current.Tracks[sub.Id]
			label := sub.Label
			if label == "" {
				label = sub.Id
			}
			destination.MasteryTracks = append(destination.MasteryTracks, DesktopMasteryTrack{ID: sub.Id, Label: label, Level: level.Level, MaxLevel: sub.MaxLevel, XP: level.Xp, Known: level.Level > 0})
		}
	}
	return destination
}
