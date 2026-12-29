package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

type CategoryStatisticsReport struct {
	Totals       ChallengeTotals
	Destinations []DestinationCategoryStatistics
}

type DestinationCategoryStatistics struct {
	ID         string
	Name       string
	Global     bool
	Totals     ChallengeTotals
	Categories []CategoryStatistics
}

type CategoryStatistics struct {
	Category string
	Totals   ChallengeTotals
}

// Aggregate the full selected catalog before filtering by completion. Catalog
// keys are challenge IDs, so mode and package memberships cannot inflate totals.
func buildCategoryStatistics(catalog Catalog, profile PlayerProfile, destinationID string) CategoryStatisticsReport {
	report := CategoryStatisticsReport{Destinations: []DestinationCategoryStatistics{}}
	names := destinationNames(catalog)
	type groupKey struct {
		id     string
		global bool
	}
	groups := make(map[groupKey]*DestinationCategoryStatistics)
	counts := make(map[groupKey]map[string]ChallengeTotals)
	if destinationID != "" {
		name := names[destinationID]
		if name == "" {
			name = catalog.Locations.name(destinationID)
		}
		groups[groupKey{id: destinationID}] = &DestinationCategoryStatistics{ID: destinationID, Name: name, Categories: []CategoryStatistics{}}
	}
	for id, challenge := range catalog.Challenges {
		destination := challengeDestination(challenge, catalog.Locations)
		global := challenge.Type == "global"
		if destinationID != "" && (global || destination != destinationID) {
			continue
		}
		key := groupKey{id: destination, global: global}
		if groups[key] == nil {
			name := names[destination]
			if global {
				name = "Global"
			} else if name == "" {
				name = "Unassigned"
			}
			groups[key] = &DestinationCategoryStatistics{ID: destination, Name: name, Global: global, Categories: []CategoryStatistics{}}
		}
		if counts[key] == nil {
			counts[key] = make(map[string]ChallengeTotals)
		}
		category := challenge.Category
		if strings.TrimSpace(category) == "" {
			category = "Uncategorized"
		}
		count := counts[key][category]
		count.Total++
		groups[key].Totals.Total++
		report.Totals.Total++
		if profile.Extensions.ChallengeProgression[id].Completed {
			count.Completed++
			groups[key].Totals.Completed++
			report.Totals.Completed++
		}
		counts[key][category] = count
	}
	for key, group := range groups {
		finishTotals(&group.Totals)
		for category, totals := range counts[key] {
			finishTotals(&totals)
			group.Categories = append(group.Categories, CategoryStatistics{Category: category, Totals: totals})
		}
		slices.SortFunc(group.Categories, func(a, b CategoryStatistics) int { return cmp.Compare(a.Category, b.Category) })
		report.Destinations = append(report.Destinations, *group)
	}
	slices.SortFunc(report.Destinations, func(a, b DestinationCategoryStatistics) int {
		if a.Global != b.Global {
			if a.Global {
				return 1
			}
			return -1
		}
		if order := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	finishTotals(&report.Totals)
	return report
}

func printCategoryStatistics(report CategoryStatisticsReport) {
	fmt.Println("\nChallenge completion by category:")
	if len(report.Destinations) == 0 {
		fmt.Println("No challenges found in the selected catalog.")
		return
	}
	for _, destination := range report.Destinations {
		fmt.Printf("\n%s\n", destination.Name)
		if destination.Totals.Total == 0 {
			fmt.Println("No challenges found for this destination.")
			continue
		}
		writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(writer, "Category\tCompleted\tOutstanding\tTotal\tCompletion")
		for _, category := range destination.Categories {
			printCategoryStatisticsRow(writer, category.Category, category.Totals)
		}
		printCategoryStatisticsRow(writer, "Total", destination.Totals)
		writer.Flush()
	}
}

func printCategoryStatisticsRow(writer io.Writer, label string, totals ChallengeTotals) {
	fmt.Fprintf(writer, "%s\t%d\t%d\t%d\t%.1f%%\n", label, totals.Completed, totals.Outstanding, totals.Total, totals.CompletionPercent)
}

// Apply the destination filter to every existing summary section too.
func summaryCatalog(catalog Catalog, destinationID string) Catalog {
	if destinationID == "" {
		return catalog
	}
	filtered := Catalog{
		Challenges: make(map[string]ChallengeItem), Contracts: make(map[string]MissionMetadata),
		Masteries: make(map[string]MasteryFile), Locations: catalog.Locations,
	}
	for id, challenge := range catalog.Challenges {
		if challenge.Type != "global" && challengeDestination(challenge, catalog.Locations) == destinationID {
			filtered.Challenges[id] = challenge
		}
	}
	for id, contract := range catalog.Contracts {
		if catalog.Locations.parent(contract.Location) == destinationID {
			filtered.Contracts[id] = contract
			continue
		}
		// An Arcade series can span multiple destinations.
		if contract.GroupDefinition != nil {
			for _, childID := range contract.GroupDefinition.Order {
				if catalog.Locations.parent(catalog.Contracts[childID].Location) == destinationID {
					filtered.Contracts[id] = contract
					break
				}
			}
		}
	}
	if mastery, exists := catalog.Masteries[destinationID]; exists {
		filtered.Masteries[destinationID] = mastery
	}
	return filtered
}
