package main

import (
	"fmt"
	"slices"
	"strings"
)

func isSniperChallenge(challenge ChallengeItem, contracts map[string]MissionMetadata) bool {
	if slices.Contains(challenge.Modes, modeSniper) {
		return true
	}
	for _, id := range challenge.InclusionData.ContractIds {
		if contracts[id].Type == "sniper" {
			return true
		}
	}
	return false
}

func sniperDestination(challenge ChallengeItem) string {
	if challenge.ParentLocationId != "" {
		return challenge.ParentLocationId
	}
	if challenge.DestinationId != "" {
		return challenge.DestinationId
	}
	return challenge.LocationId
}

func shortSniperLocation(name string) string {
	if name == "" {
		return "Unknown"
	}
	return strings.TrimSpace(strings.SplitN(name, ",", 2)[0])
}

// Without a changed track, use the mission's declared single-player loadout.
// If metadata is insufficient, retain the explicitly labelled track list.
func defaultSniperTrack(challenge ChallengeItem, contracts map[string]MissionMetadata, masteries map[string]MasteryFile) string {
	subs := masteries[sniperDestination(challenge)].SubPackages
	if len(subs) == 1 {
		return subs[0].Id
	}
	for _, id := range challenge.InclusionData.ContractIds {
		for _, setup := range contracts[id].CharacterSetup {
			if setup.Mode != "singleplayer" {
				continue
			}
			for _, character := range setup.Characters {
				for _, sub := range subs {
					if slices.Contains(character.MandatoryLoadout, sub.Id) {
						return sub.Id
					}
				}
			}
		}
	}
	return ""
}

func changedSniperTrack(challenge ChallengeItem, before, after PlayerProgression, catalog Catalog) string {
	location := sniperDestination(challenge)
	var changed []string
	for _, sub := range catalog.Masteries[location].SubPackages {
		previous := before.Locations[location].Tracks[sub.Id]
		current := after.Locations[location].Tracks[sub.Id]
		if current.Level > 0 && current != previous {
			changed = append(changed, sub.Id)
		}
	}
	if len(changed) == 1 {
		return changed[0]
	}
	if len(changed) > 1 {
		return ""
	}
	return defaultSniperTrack(challenge, catalog.Contracts, catalog.Masteries)
}

func formatSniperMastery(challenge ChallengeItem, track string, progression PlayerProgression, masteries map[string]MasteryFile) string {
	if track == "" {
		return formatMasteryProgress(challenge, progression, masteries)
	}
	location := sniperDestination(challenge)
	current := progression.Locations[location].Tracks[track]
	for _, sub := range masteries[location].SubPackages {
		if sub.Id == track && current.Level > 0 {
			return fmt.Sprintf("%d/%d", current.Level, sub.MaxLevel)
		}
	}
	return "Unknown"
}

func printSniperMasteryUpdate(location string, sub MasterySubPackage, profile PlayerProfile, catalog Catalog) {
	label := sub.Label
	if label == "" {
		label = sub.Id
	}
	var titles []string
	for _, contract := range catalog.Contracts {
		if contract.Type == "sniper" && catalog.Locations.parent(contract.Location) == location {
			title := missionDisplayTitle(contract)
			if !slices.Contains(titles, title) {
				titles = append(titles, title)
			}
		}
	}
	slices.Sort(titles)
	mission := strings.Join(titles, "; ")
	if mission == "" {
		mission = "Unknown"
	}
	completed, total := 0, 0
	for id, challenge := range catalog.Challenges {
		if isSniperChallenge(challenge, catalog.Contracts) && sniperDestination(challenge) == location {
			total++
			if profile.Extensions.ChallengeProgression[id].Completed {
				completed++
			}
		}
	}
	fmt.Printf("%-12s %s\n", "Updated:", mastery_color.Sprintf("Sniper mastery (%s)", label))
	fmt.Printf("%-12s %s\n", "Mission:", mission_color.Sprint(mission))
	fmt.Printf("%-12s %s\n", "Location:", location_color.Sprint(shortSniperLocation(catalog.Locations.name(location))))
	fmt.Printf("%-12s %s\n", "Mastery:", mastery_color.Sprint(formatSniperMastery(ChallengeItem{ParentLocationId: location}, sub.Id, profile.Extensions.Progression, catalog.Masteries)))
	fmt.Printf("%-12s %s\n\n", "Progress:", progression_color.Sprintf("%d/%d", completed, total))
}
