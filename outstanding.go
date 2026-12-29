package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/fatih/color"
)

// These report types contain data only, so a desktop view can reuse the query.
type ChallengeTotals struct {
	Completed         int
	Outstanding       int
	Total             int
	CompletionPercent float64
}

type OutstandingReport struct {
	Totals       ChallengeTotals
	Destinations []OutstandingDestination
	FilterLabels []string
}

type OutstandingDestination struct {
	ID       string
	Name     string
	Global   bool
	Totals   ChallengeTotals
	Missions []OutstandingMission
}

type OutstandingMission struct {
	MissionIDs []string
	Name       string
	Challenges []OutstandingChallenge
}

type OutstandingChallenge struct {
	ID            string
	Name          string
	Description   string
	Category      string
	DestinationID string
	Mission       string
	MissionIDs    []string
	Modes         []string
}

func challengeDestination(challenge ChallengeItem, locations LocationIndex) string {
	if challenge.Type == "global" {
		return ""
	}
	for _, id := range []string{challenge.ParentLocationId, challenge.DestinationId, challenge.LocationId} {
		if id != "" && !strings.HasPrefix(id, "GLOBAL_") {
			return locations.parent(id)
		}
	}
	return ""
}

func destinationNames(catalog Catalog) map[string]string {
	names := make(map[string]string)
	for id := range catalog.Locations.Parents {
		names[id] = catalog.Locations.name(id)
	}
	for _, id := range slices.Sorted(maps.Keys(catalog.Challenges)) {
		challenge := catalog.Challenges[id]
		destination := challengeDestination(challenge, catalog.Locations)
		if destination == "" {
			continue
		}
		if _, exists := names[destination]; exists {
			continue
		}
		name := catalog.Locations.name(destination)
		if name == destination && challenge.Location != "" {
			name = challenge.Location
		}
		names[destination] = name
	}
	return names
}

func resolveDestination(input string, catalog Catalog) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("destination must not be empty")
	}
	names := destinationNames(catalog)
	// An exact parent ID takes precedence over name aliases.
	for id := range names {
		if strings.EqualFold(input, id) {
			return id, nil
		}
	}
	var matches []string
	for id, name := range names {
		shortName := strings.TrimSpace(strings.SplitN(name, ",", 2)[0])
		if strings.EqualFold(input, name) || strings.EqualFold(input, shortName) || strings.EqualFold(input, formatLocationName(id)) {
			matches = append(matches, id)
		}
	}
	slices.Sort(matches)
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous destination %q; use a location ID: %s", input, strings.Join(matches, ", "))
	}
	return "", fmt.Errorf("unknown destination %q; use a destination name or parent location ID", input)
}

func finishTotals(totals *ChallengeTotals) {
	totals.Outstanding = totals.Total - totals.Completed
	if totals.Total > 0 {
		totals.CompletionPercent = 100 * float64(totals.Completed) / float64(totals.Total)
	}
}

// A location-scoped challenge belongs to a map variant, not necessarily the
// entire destination. Use that variant's primary mission for report grouping.
// This is a display association; it does not change challenge applicability
// in Contracts, Escalations, or other modes on the same map.
func outstandingMission(challenge ChallengeItem, catalog Catalog) ([]string, string) {
	if challenge.Type == "global" {
		return nil, "Global"
	}
	ids := slices.Clone(challenge.InclusionData.ContractIds)
	if len(ids) == 0 && challenge.Type == "location" && challenge.LocationId != "" &&
		challenge.LocationId != challengeDestination(challenge, catalog.Locations) &&
		len(challenge.InclusionData.ContractTypes) == 0 && !slices.Contains(challenge.Tags, "elusive") {
		for id, contract := range catalog.Contracts {
			if contract.Location != challenge.LocationId {
				continue
			}
			switch contract.Type {
			case "mission", "flashback", "campaign", "tutorial", "sniper":
				if ChallengeAppliesToContract(challenge, contract, catalog.Locations, catalog.Contracts) {
					ids = append(ids, id)
				}
			}
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	challenge.InclusionData.ContractIds = ids
	return ids, resolveMissionName(challenge, catalog.Contracts)
}

// destinationID is empty for all destinations. Global challenges are listed
// once in their own group and excluded from a destination-specific report.
func buildOutstandingReport(catalog Catalog, profile PlayerProfile, destinationID string) OutstandingReport {
	return buildFilteredOutstandingReport(catalog, profile, ChallengeFilters{DestinationID: destinationID})
}

func buildFilteredOutstandingReport(catalog Catalog, profile PlayerProfile, filters ChallengeFilters) OutstandingReport {
	destinationID := filters.DestinationID
	report := OutstandingReport{Destinations: []OutstandingDestination{}, FilterLabels: challengeFilterLabels(catalog, filters)}
	names := destinationNames(catalog)
	type groupKey struct {
		id     string
		global bool
	}
	groups := make(map[groupKey]*OutstandingDestination)
	rows := make(map[groupKey]map[string][]OutstandingChallenge)
	if destinationID != "" {
		name := names[destinationID]
		if name == "" {
			name = catalog.Locations.name(destinationID)
		}
		groups[groupKey{id: destinationID}] = &OutstandingDestination{ID: destinationID, Name: name, Missions: []OutstandingMission{}}
	}
	for _, challenge := range queryChallenges(catalog, filters) {
		id := challenge.Id
		global := challenge.Type == "global"
		destination := challengeDestination(challenge, catalog.Locations)
		key := groupKey{id: destination, global: global}
		group := groups[key]
		if group == nil {
			name := names[destination]
			if global {
				name = "Global"
			} else if name == "" {
				name = "Unassigned"
			}
			group = &OutstandingDestination{ID: destination, Name: name, Global: global, Missions: []OutstandingMission{}}
			groups[key] = group
		}
		group.Totals.Total++
		report.Totals.Total++
		if profile.Extensions.ChallengeProgression[id].Completed {
			group.Totals.Completed++
			report.Totals.Completed++
			continue
		}
		category := challengeCategory(challenge)
		name := challengeDisplayName(challenge)
		missionIDs, missionName := outstandingMission(challenge, catalog)
		entry := OutstandingChallenge{
			ID: id, Name: name, Description: challengeDisplayDescription(challenge),
			Category: category, DestinationID: destination, Mission: missionName,
			MissionIDs: missionIDs, Modes: slices.Clone(challenge.Modes),
		}
		if rows[key] == nil {
			rows[key] = make(map[string][]OutstandingChallenge)
		}
		missionKey := "contracts:" + strings.Join(missionIDs, "\x00")
		if len(missionIDs) == 0 {
			missionKey = "scope:" + entry.Mission
		}
		rows[key][missionKey] = append(rows[key][missionKey], entry)
	}
	for key, group := range groups {
		finishTotals(&group.Totals)
		for _, entries := range rows[key] {
			slices.SortFunc(entries, func(a, b OutstandingChallenge) int {
				if order := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
					return order
				}
				return cmp.Compare(a.ID, b.ID)
			})
			group.Missions = append(group.Missions, OutstandingMission{Name: entries[0].Mission, MissionIDs: slices.Clone(entries[0].MissionIDs), Challenges: entries})
		}
		slices.SortFunc(group.Missions, func(a, b OutstandingMission) int {
			// Destination-wide/global/unresolved entries follow named missions.
			if (len(a.MissionIDs) == 0) != (len(b.MissionIDs) == 0) {
				if len(a.MissionIDs) == 0 {
					return 1
				}
				return -1
			}
			if order := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
				return order
			}
			return cmp.Compare(strings.Join(a.MissionIDs, "\x00"), strings.Join(b.MissionIDs, "\x00"))
		})
		report.Destinations = append(report.Destinations, *group)
	}
	slices.SortFunc(report.Destinations, func(a, b OutstandingDestination) int {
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

func printOutstandingReport(report OutstandingReport) {
	if len(report.FilterLabels) > 0 {
		fmt.Println("Filters:", strings.Join(report.FilterLabels, "; "))
		fmt.Println("Totals apply to matching challenges.")
		fmt.Println()
		if report.Totals.Total == 0 {
			fmt.Println("No challenges match the selected filters.")
			return
		}
	}
	if len(report.Destinations) == 0 {
		fmt.Println("No challenges found in the selected catalog.")
		return
	}
	for _, destination := range report.Destinations {
		fmt.Println(destination.Name)
		if destination.Totals.Total == 0 {
			fmt.Println("No challenges found for this destination.")
			fmt.Println()
			continue
		}
		fmt.Printf("Completed:   %d/%d (%.1f%%)\n", destination.Totals.Completed, destination.Totals.Total, destination.Totals.CompletionPercent)
		fmt.Printf("Outstanding: %d\n\n", destination.Totals.Outstanding)
		if destination.Totals.Outstanding == 0 {
			fmt.Println("All challenges complete.")
			fmt.Println()
			continue
		}
		for _, mission := range destination.Missions {
			fmt.Println(mission_color.Sprint(color.New(color.Bold).Sprintf("Mission: %s", mission.Name)))
			fmt.Println()
			for _, challenge := range mission.Challenges {
				fmt.Println(challenge.Name)
				if challenge.Description != "" {
					for _, line := range strings.Split(challenge.Description, "\n") {
						fmt.Printf("  %s\n", line)
					}
				}
				fmt.Printf("  Category: %s\n\n", challenge.Category)
			}
		}
	}
}

func validateReportFlags(summary, outstanding, history bool, destination string) error {
	if (summary && outstanding) || (summary && history) || (outstanding && history) {
		return fmt.Errorf("--summary, --outstanding and --history cannot be combined")
	}
	if destination != "" && !outstanding && !summary && !history {
		return fmt.Errorf("--destination requires --summary, --outstanding or --history")
	}
	return nil
}
