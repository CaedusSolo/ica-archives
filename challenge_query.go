package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

func validateChallengeFilterFlags(outstanding bool, input ChallengeFilterInput) error {
	for _, field := range []struct{ name, value string }{
		{"search", input.Search}, {"mission", input.Mission}, {"category", input.Category}, {"mode", input.Mode},
	} {
		if field.value == "" {
			continue
		}
		if !outstanding {
			return fmt.Errorf("--%s requires --outstanding", field.name)
		}
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("--%s must not be blank", field.name)
		}
	}
	return nil
}

func resolveChallengeFilters(catalog Catalog, destinationID string, input ChallengeFilterInput) (ChallengeFilters, error) {
	filters := ChallengeFilters{DestinationID: destinationID, Search: strings.TrimSpace(input.Search)}
	var err error
	if input.Mission != "" {
		filters.MissionID, err = resolveMissionFilter(catalog, destinationID, input.Mission)
		if err != nil {
			return filters, err
		}
	}
	if input.Category != "" {
		categories := []string{}
		for _, challenge := range catalog.Challenges {
			categories = append(categories, challengeCategory(challenge))
		}
		filters.Category, err = resolveFilterChoice("category", input.Category, categories)
		if err != nil {
			return filters, err
		}
	}
	if input.Mode != "" {
		modes := []string{modeStory, modeElusive, modeContracts, modeSniper, modeArcade, "Special Assignment", "Escalation", "Unknown"}
		for _, challenge := range catalog.Challenges {
			modes = append(modes, challenge.Modes...)
		}
		filters.Mode, err = resolveFilterChoice("mode", input.Mode, modes)
	}
	return filters, err
}

func resolveFilterChoice(label, input string, choices []string) (string, error) {
	slices.Sort(choices)
	choices = slices.Compact(choices)
	for _, choice := range choices {
		if strings.EqualFold(strings.TrimSpace(input), choice) {
			return choice, nil
		}
	}
	return "", fmt.Errorf("unknown %s %q; available values: %s", label, input, strings.Join(choices, ", "))
}

func challengeCategory(challenge ChallengeItem) string {
	if challenge.Category == "" {
		return "Uncategorized"
	}
	return challenge.Category
}

// A series selection includes its known levels. Keep the full contract catalog
// available so group membership and challenge applicability remain meaningful.
func missionFilterContracts(catalog Catalog, missionID, destinationID string) []MissionMetadata {
	mission, exists := catalog.Contracts[missionID]
	if !exists {
		return nil
	}
	candidates := []MissionMetadata{mission}
	if mission.GroupDefinition != nil {
		for _, id := range mission.GroupDefinition.Order {
			if child, exists := catalog.Contracts[id]; exists {
				candidates = append(candidates, child)
			}
		}
	}
	return slices.DeleteFunc(candidates, func(contract MissionMetadata) bool {
		return contract.Type == "" || contract.Type == "creation" ||
			(destinationID != "" && catalog.Locations.parent(contract.Location) != destinationID)
	})
}

func resolveMissionFilter(catalog Catalog, destinationID, input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("mission must not be blank")
	}
	var matches []string
	for id, mission := range catalog.Contracts {
		if mission.Type == "" || mission.Type == "creation" {
			continue
		}
		if strings.EqualFold(input, id) {
			if len(missionFilterContracts(catalog, id, destinationID)) == 0 {
				return "", fmt.Errorf("mission %q is not at the selected destination", input)
			}
			return id, nil
		}
		if strings.EqualFold(input, missionDisplayTitle(mission)) && len(missionFilterContracts(catalog, id, destinationID)) > 0 {
			matches = append(matches, id)
		}
	}
	slices.Sort(matches)
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous mission %q; select a destination or use a contract ID: %s", input, strings.Join(matches, ", "))
	}
	return "", fmt.Errorf("unknown mission %q in the selected catalog; use an exact mission title or contract ID", input)
}

// queryChallenges returns matching definitions regardless of completion status.
// Consumers can calculate totals before hiding completed challenges. The returned
// definitions are read-only; display reports copy any slices exposed to callers.
func queryChallenges(catalog Catalog, filters ChallengeFilters) []ChallengeItem {
	search := strings.ToLower(strings.TrimSpace(filters.Search))
	contracts := missionFilterContracts(catalog, filters.MissionID, filters.DestinationID)
	matches := []ChallengeItem{}
	for id, challenge := range catalog.Challenges {
		if filters.GlobalOnly && challenge.Type != "global" {
			continue
		}
		if filters.DestinationID != "" && (challenge.Type == "global" || challengeDestination(challenge, catalog.Locations) != filters.DestinationID) {
			continue
		}
		if filters.MissionID != "" && !slices.ContainsFunc(contracts, func(contract MissionMetadata) bool {
			return ChallengeAppliesToContract(challenge, contract, catalog.Locations, catalog.Contracts)
		}) {
			continue
		}
		if filters.Category != "" && !strings.EqualFold(filters.Category, challengeCategory(challenge)) {
			continue
		}
		if filters.Mode != "" && !slices.ContainsFunc(challenge.Modes, func(mode string) bool { return strings.EqualFold(mode, filters.Mode) }) &&
			!(strings.EqualFold(filters.Mode, "Unknown") && len(challenge.Modes) == 0) {
			continue
		}
		challenge.Id = id
		if search != "" && !strings.Contains(strings.ToLower(challengeDisplayName(challenge)), search) &&
			!strings.Contains(strings.ToLower(challengeDisplayDescription(challenge)), search) {
			continue
		}
		matches = append(matches, challenge)
	}
	slices.SortFunc(matches, func(a, b ChallengeItem) int {
		if order := cmp.Compare(strings.ToLower(challengeDisplayName(a)), strings.ToLower(challengeDisplayName(b))); order != 0 {
			return order
		}
		return cmp.Compare(a.Id, b.Id)
	})
	return matches
}

func challengeFilterLabels(catalog Catalog, filters ChallengeFilters) []string {
	var labels []string
	if filters.Search != "" {
		labels = append(labels, fmt.Sprintf("search=%q", filters.Search))
	}
	if filters.MissionID != "" {
		name := filters.MissionID
		if mission, exists := catalog.Contracts[filters.MissionID]; exists {
			name = missionDisplayTitle(mission)
		}
		labels = append(labels, fmt.Sprintf("mission=%q", name))
	}
	if filters.Category != "" {
		labels = append(labels, fmt.Sprintf("category=%q", filters.Category))
	}
	if filters.Mode != "" {
		labels = append(labels, fmt.Sprintf("mode=%q", filters.Mode))
	}
	return labels
}
