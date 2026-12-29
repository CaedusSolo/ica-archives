package main

import (
	"fmt"
	"maps"
	"slices"
)

type ChallengeCount struct {
	Label            string
	Completed, Total int
}

func challengeCounts(challenge ChallengeItem, challenges map[string]ChallengeItem, progression Objectives) []ChallengeCount {
	if len(challenge.Modes) == 0 {
		completed, total := getDestinationProgress(challenge.Location, challenges, progression)
		return []ChallengeCount{{Completed: completed, Total: total}}
	}
	var counts []ChallengeCount
	for _, mode := range challenge.Modes {
		label := mode + " / " + challenge.Location
		if challenge.Type == "global" {
			label = mode + " / " + challenge.Category + " milestones"
		}
		if challenge.Category == "arcade" {
			label = "Arcade challenges"
		}
		count := ChallengeCount{Label: label}
		for id, candidate := range challenges {
			if !slices.Contains(candidate.Modes, mode) {
				continue
			}
			switch {
			case challenge.Category == "arcade":
				if candidate.Category != "arcade" {
					continue
				}
			case challenge.Type == "global":
				if candidate.Type != "global" || candidate.Category != challenge.Category {
					continue
				}
			default:
				if candidate.Type == "global" || candidate.Category == "arcade" || candidate.DestinationId != challenge.DestinationId {
					continue
				}
			}
			count.Total++
			if progression[id].Completed {
				count.Completed++
			}
		}
		counts = append(counts, count)
	}
	return counts
}

// Keep each display step separate from both immutable profile snapshots.
// All events in one poll use the latest mastery but increment challenge counts
// from the previous challenge progression one completion at a time.
func printProfileChanges(before, after PlayerProfile, catalog Catalog) {
	progression := maps.Clone(before.Extensions.ChallengeProgression)
	if progression == nil {
		progression = make(Objectives)
	}
	diff := newlyCompletedChallenges(before.Extensions.ChallengeProgression, after.Extensions.ChallengeProgression)
	shownSniperMastery := make(map[string]string)
	slices.Sort(diff) // Stable display order; the profile does not record completion order.
	for _, id := range diff {
		progression[id] = after.Extensions.ChallengeProgression[id]
		challenge, exists := catalog.Challenges[id]
		if !exists {
			fmt.Printf("Completed:   %s (unknown challenge)\n\n", id)
			continue
		}
		if isSniperChallenge(challenge, catalog.Contracts) {
			track := changedSniperTrack(challenge, before.Extensions.Progression, after.Extensions.Progression, catalog)
			shownSniperMastery[sniperDestination(challenge)] = track
			printCompletedChallenge(challenge, catalog.Challenges, catalog.Contracts, progression, after.Extensions.Progression, catalog.Masteries, track)
		} else {
			printCompletedChallenge(challenge, catalog.Challenges, catalog.Contracts, progression, after.Extensions.Progression, catalog.Masteries)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(after.Extensions.PeacockPlayedContracts)) {
		history := after.Extensions.PeacockPlayedContracts[id]
		if !history.Completed || before.Extensions.PeacockPlayedContracts[id].Completed || history.IsEscalation {
			continue
		}
		contract, exists := catalog.Contracts[id]
		if !exists {
			fmt.Printf("Contract completed: %s (metadata unavailable)\n\n", id)
			continue
		}
		if modeForContract(contract.Type) != modeContracts {
			continue
		}
		fmt.Printf("Contract completed: %s\nMode:        Contracts (%s)\nLocation:    %s\n\n",
			missionDisplayTitle(contract), contract.Type, catalog.Locations.name(catalog.Locations.parent(contract.Location)))
	}
	for _, id := range slices.Sorted(maps.Keys(catalog.Contracts)) {
		contract := catalog.Contracts[id]
		if contract.Type != "arcade" || contract.GroupDefinition == nil {
			continue
		}
		previous := arcadeProgress(id, before.Extensions, contract)
		current := arcadeProgress(id, after.Extensions, contract)
		if previous == current {
			continue
		}
		fmt.Printf("Arcade:      %s\n%s\n\n", missionDisplayTitle(contract), current)
	}
	// Sniper mastery can advance on a run without completing a new challenge.
	for _, id := range slices.Sorted(maps.Keys(catalog.Masteries)) {
		mastery := catalog.Masteries[id]
		for _, sub := range mastery.SubPackages {
			previous := before.Extensions.Progression.Locations[id].Tracks[sub.Id]
			current := after.Extensions.Progression.Locations[id].Tracks[sub.Id]
			if current.Level < 1 || current.Level == previous.Level {
				continue
			}
			if track, shown := shownSniperMastery[id]; shown && (track == "" || track == sub.Id) {
				continue
			}
			printSniperMasteryUpdate(id, sub, after, catalog)
		}
	}
}

func arcadeProgress(id string, profile Extensions, contract MissionMetadata) string {
	if contract.GroupDefinition == nil || len(contract.GroupDefinition.Order) == 0 {
		return "Series progress: Unknown"
	}
	total := len(contract.GroupDefinition.Order)
	if slices.Contains(profile.PeacockCompletedEscalations, id) {
		return fmt.Sprintf("Series progress: %d/%d completed", total, total)
	}
	current := profile.PeacockEscalations[id]
	if current == 0 {
		current = 1
	}
	if current < 1 || current > total {
		return "Series progress: Unknown"
	}
	return fmt.Sprintf("Series progress: %d/%d completed (current level %d)", current-1, total, current)
}

func printSummary(profile PlayerProfile, catalog Catalog, destinationID string) {
	statistics := buildCategoryStatistics(catalog, profile, destinationID)
	catalog = summaryCatalog(catalog, destinationID)
	if destinationID != "" {
		fmt.Printf("Summary: %s\n\n", catalog.Locations.name(destinationID))
	}
	counts := make(map[string]ChallengeCount)
	for id, challenge := range catalog.Challenges {
		for _, mode := range challenge.Modes {
			count := counts[mode]
			count.Total++
			if profile.Extensions.ChallengeProgression[id].Completed {
				count.Completed++
			}
			counts[mode] = count
		}
	}
	fmt.Println("Challenges by applicable mode (shared challenges can appear in several modes):")
	for _, mode := range slices.Sorted(maps.Keys(counts)) {
		count := counts[mode]
		fmt.Printf("  %s: %d/%d\n", mode, count.Completed, count.Total)
	}
	completed, total := 0, 0
	for id, contract := range catalog.Contracts {
		if modeForContract(contract.Type) != modeContracts {
			continue
		}
		total++
		if profile.Extensions.PeacockPlayedContracts[id].Completed {
			completed++
		}
	}
	fmt.Printf("Known local/featured contracts completed: %d/%d\n", completed, total)
	fmt.Println("Arcade series:")
	for _, id := range slices.Sorted(maps.Keys(catalog.Contracts)) {
		contract := catalog.Contracts[id]
		if contract.Type == "arcade" && contract.GroupDefinition != nil {
			fmt.Printf("  %s: %s\n", missionDisplayTitle(contract), arcadeProgress(id, profile.Extensions, contract))
		}
	}
	fmt.Println("Mastery:")
	for _, id := range slices.Sorted(maps.Keys(catalog.Masteries)) {
		fmt.Printf("  %s: %s\n", catalog.Locations.name(id), formatMasteryProgress(ChallengeItem{ParentLocationId: id}, profile.Extensions.Progression, catalog.Masteries))
	}
	printCategoryStatistics(statistics)
}
