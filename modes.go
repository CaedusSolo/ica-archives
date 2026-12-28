package main

import (
	"encoding/json/v2"
	"slices"
	"strings"
)

const (
	modeStory     = "Story"
	modeElusive   = "Elusive Target"
	modeContracts = "Contracts"
	modeSniper    = "Sniper Assassin"
	modeArcade    = "Arcade"
)

func modeForContract(kind string) string {
	switch kind {
	case "mission", "tutorial":
		return modeStory
	case "flashback":
		return "Special Assignment"
	case "escalation":
		return "Escalation"
	case "elusive":
		return modeElusive
	case "featured", "usercreated":
		return modeContracts
	case "sniper":
		return modeSniper
	case "arcade":
		return modeArcade
	}
	return ""
}

func (data *InclusionData) UnmarshalJSON(input []byte) error {
	type plain InclusionData
	var value plain
	if err := json.Unmarshal(input, &value); err != nil {
		return err
	}
	*data = InclusionData(value)
	data.Defined = string(input) != "null"
	return nil
}

// Global inclusion fields are conjunctive. Nil (missing/null) and empty
// arrays have different meanings in Peacock's data.
func matchesInclusion(data InclusionData, contract MissionMetadata) bool {
	checks := 0
	for _, pair := range []struct {
		values []string
		value  string
	}{
		{data.ContractIds, contract.Id}, {data.ContractTypes, contract.Type}, {data.Locations, contract.Location},
	} {
		if pair.values != nil {
			checks++
			if !slices.Contains(pair.values, pair.value) {
				return false
			}
		}
	}
	if data.GameModes != nil {
		checks++
		if !slices.ContainsFunc(contract.Gamemodes, func(mode string) bool { return slices.Contains(data.GameModes, mode) }) {
			return false
		}
	}
	return checks > 0 || !data.Defined
}

func ChallengeAppliesToContract(challenge ChallengeItem, contract MissionMetadata, locations LocationIndex, contracts map[string]MissionMetadata) bool {
	if contract.Id == "" || contract.Type == "creation" || slices.Contains(challenge.Tags, "pro1") {
		return false
	}
	group := contract
	if parent, exists := contracts[contract.InGroup]; exists {
		group = parent
	}
	excludeParent := locations.Children[contract.Location].Properties.ExcludeParentChallenges
	parent := locations.parent(contract.Location)
	challengeParent := challenge.ParentLocationId
	if challengeParent == "" {
		challengeParent = challenge.DestinationId
	}
	if challengeParent == "" {
		challengeParent = locations.parent(challenge.LocationId)
	}
	sameDestination := parent != "" && parent == challengeParent

	if challenge.Type == "global" {
		pack := slices.ContainsFunc(challenge.Tags, func(tag string) bool { return strings.HasSuffix(tag, "-pack") })
		if pack && (sameDestination || slices.Contains(challenge.PackageLocations, parent)) && !excludeParent {
			return true
		}
		return matchesInclusion(challenge.InclusionData, group)
	}
	// ET challenges do not carry over to their Arcade counterparts.
	if slices.Contains(challenge.Tags, "elusive") && group.Type != "elusive" {
		return false
	}
	if slices.Contains(challenge.InclusionData.ContractIds, group.Id) || slices.Contains(challenge.InclusionData.ContractIds, contract.Id) {
		return true
	}
	if sameDestination && slices.Contains(challenge.InclusionData.ContractTypes, contract.Type) {
		return true
	}
	locationWide := challenge.Type == "location" || challenge.Type == "parentlocation" ||
		(len(challenge.InclusionData.ContractIds) == 0 && len(challenge.InclusionData.ContractTypes) == 0)
	return locationWide && ((challenge.LocationId != "" && challenge.LocationId == contract.Location) ||
		(sameDestination && challenge.LocationId == challengeParent && !excludeParent))
}

func challengeModes(challenge ChallengeItem, contracts map[string]MissionMetadata, locations LocationIndex) []string {
	modes := make(map[string]bool)
	for _, contract := range contracts {
		mode := modeForContract(contract.Type)
		if mode != "" && ChallengeAppliesToContract(challenge, contract, locations, contracts) {
			modes[mode] = true
		}
	}
	// Milestones remain visible even when no local custom contract is installed.
	if challenge.Type == "global" && challenge.InclusionData.ContractIds == nil && challenge.InclusionData.Locations == nil && challenge.InclusionData.GameModes == nil {
		for _, kind := range challenge.InclusionData.ContractTypes {
			if mode := modeForContract(kind); mode != "" {
				modes[mode] = true
			}
		}
	}
	result := make([]string, 0, len(modes))
	for mode := range modes {
		result = append(result, mode)
	}
	slices.Sort(result)
	return result
}

func formatModes(modes []string) string {
	if len(modes) == 0 {
		return "Unknown"
	}
	if len(modes) == 1 {
		return modes[0]
	}
	return "Shared: " + strings.Join(modes, ", ")
}
