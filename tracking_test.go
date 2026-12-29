package main

import (
	"maps"
	"strings"
	"testing"
)

func TestBatchCompletionsIncrementFromBefore(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{Challenges: map[string]ChallengeItem{}, Masteries: map[string]MasteryFile{"paris": {MaxLevel: 20}}}
	for _, id := range []string{"already", "first", "second"} {
		catalog.Challenges[id] = ChallengeItem{Id: id, Name: id, Location: "Paris", DestinationId: "paris", ParentLocationId: "paris", Modes: []string{modeStory}}
	}
	before := PlayerProfile{Extensions: Extensions{ChallengeProgression: Objectives{"already": {Completed: true}, "first": {}, "second": {}}}}
	after := PlayerProfile{Extensions: Extensions{
		ChallengeProgression: Objectives{"already": {Completed: true}, "first": {Completed: true}, "second": {Completed: true}},
		Progression:          PlayerProgression{Locations: map[string]LocationMastery{"paris": {Level: 14}}},
	}}
	original := maps.Clone(before.Extensions.ChallengeProgression)
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	first := strings.Index(output, "Progress:    2/3")
	second := strings.Index(output, "Progress:    3/3")
	if first < 0 || second <= first || strings.Count(output, "Progress:") != 2 {
		t.Fatalf("non-incremental output:\n%s", output)
	}
	if strings.Count(output, "Mastery:     14/20") != 2 {
		t.Fatalf("latest mastery missing:\n%s", output)
	}
	if !maps.Equal(original, before.Extensions.ChallengeProgression) {
		t.Fatal("previous profile mutated")
	}
	if output := captureOutput(t, func() { printTestProfileChanges(after, after, catalog) }); output != "" {
		t.Fatalf("duplicate events:\n%s", output)
	}
}

func TestBatchUnknownChallengeAndEmptyBase(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{Challenges: map[string]ChallengeItem{
		"a": {Id: "a", Location: "Paris"}, "b": {Id: "b", Location: "Paris"},
	}}
	after := PlayerProfile{Extensions: Extensions{ChallengeProgression: Objectives{"a": {Completed: true}, "b": {Completed: true}, "unknown": {Completed: true}}}}
	output := captureOutput(t, func() { printTestProfileChanges(PlayerProfile{}, after, catalog) })
	for _, want := range []string{"Progress:    1/2", "Progress:    2/2", "unknown (unknown challenge)"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q:\n%s", want, output)
		}
	}
}

func TestArcadeFinalLevelAndReset(t *testing.T) {
	series := MissionMetadata{Id: "series", Type: "arcade", Title: "Series", GroupDefinition: &ContractGroup{Order: []string{"one", "two", "three"}}}
	for _, tc := range []struct {
		name    string
		profile Extensions
		want    string
	}{
		{"new", Extensions{}, "0/3 completed (current level 1)"},
		{"at final level", Extensions{PeacockEscalations: map[string]int{"series": 3}}, "2/3 completed (current level 3)"},
		{"completed", Extensions{PeacockEscalations: map[string]int{"series": 3}, PeacockCompletedEscalations: []string{"series"}}, "3/3 completed"},
		{"invalid", Extensions{PeacockEscalations: map[string]int{"series": 5}}, "Unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := arcadeProgress("series", tc.profile, series); got != "Series progress: "+tc.want {
				t.Fatalf("got %q", got)
			}
		})
	}
	catalog := Catalog{Contracts: map[string]MissionMetadata{"series": series}}
	before := PlayerProfile{Extensions: Extensions{PeacockEscalations: map[string]int{"series": 3}}}
	after := before
	after.Extensions.PeacockCompletedEscalations = []string{"series"}
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	if !strings.Contains(output, "3/3 completed") {
		t.Fatal(output)
	}
	reset := PlayerProfile{Extensions: Extensions{PeacockEscalations: map[string]int{"series": 1}}}
	output = captureOutput(t, func() { printTestProfileChanges(after, reset, catalog) })
	if !strings.Contains(output, "0/3 completed") {
		t.Fatal(output)
	}
}

func TestContractCompletionWithoutChallenge(t *testing.T) {
	catalog := Catalog{Contracts: map[string]MissionMetadata{"custom": {Id: "custom", Type: "usercreated", Title: "My contract"}}}
	before := PlayerProfile{Extensions: Extensions{PeacockPlayedContracts: map[string]ContractHistory{"custom": {LastPlayedAt: 1}}}}
	after := PlayerProfile{Extensions: Extensions{PeacockPlayedContracts: map[string]ContractHistory{"custom": {LastPlayedAt: 2, Completed: true}, "unknown": {Completed: true}}}}
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	if !strings.Contains(output, "Contract completed: My contract") || !strings.Contains(output, "unknown (metadata unavailable)") {
		t.Fatal(output)
	}
	if output := captureOutput(t, func() { printTestProfileChanges(PlayerProfile{}, before, catalog) }); output != "" {
		t.Fatalf("played mistaken for completed: %s", output)
	}
}

func TestModeCountsDoNotSumSharedChallenges(t *testing.T) {
	shared := ChallengeItem{Id: "shared", Location: "Paris", DestinationId: "paris", Modes: []string{modeContracts, modeStory}}
	catalog := Catalog{Challenges: map[string]ChallengeItem{
		"shared":    shared,
		"story":     {Location: "Paris", DestinationId: "paris", Modes: []string{modeStory}},
		"elsewhere": {Location: "Sapienza", DestinationId: "sapienza", Modes: []string{modeStory}},
	}}
	progression := Objectives{"shared": {Completed: true}}
	counts := challengeCounts(shared, catalog.Challenges, progression)
	if len(counts) != 2 || counts[0].Completed != 1 || counts[0].Total != 1 || counts[1].Completed != 1 || counts[1].Total != 2 {
		t.Fatalf("wrong scoped counts: %#v", counts)
	}
	output := captureOutput(t, func() {
		printSummary(PlayerProfile{Extensions: Extensions{ChallengeProgression: progression}}, catalog, "")
	})
	if !strings.Contains(output, "Contracts: 1/1") || !strings.Contains(output, "Story: 1/3") {
		t.Fatal(output)
	}
}

func TestSniperLevelChangeWithoutChallenge(t *testing.T) {
	catalog := Catalog{Masteries: map[string]MasteryFile{"sniper": {SubPackages: []MasterySubPackage{
		{Id: "rifle", Label: "47", MaxLevel: 20}, {Id: "other", Label: "Knight", MaxLevel: 20},
	}}}}
	before := PlayerProfile{Extensions: Extensions{Progression: PlayerProgression{Locations: map[string]LocationMastery{
		"sniper": {Tracks: map[string]MasteryLevel{"rifle": {Level: 2}, "other": {Level: 8}}},
	}}}}
	after := PlayerProfile{Extensions: Extensions{Progression: PlayerProgression{Locations: map[string]LocationMastery{
		"sniper": {Tracks: map[string]MasteryLevel{"rifle": {Level: 3}, "other": {Level: 8}}},
	}}}}
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	if !strings.Contains(output, "Updated:     Sniper mastery (47)") || !strings.Contains(output, "Mastery:     3/20") || strings.Contains(output, "Knight") {
		t.Fatalf("wrong mastery event: %s", output)
	}
	if got := formatMasteryProgress(ChallengeItem{ParentLocationId: "sniper"}, after.Extensions.Progression, catalog.Masteries); got != "47: 3/20; Knight: 8/20" {
		t.Fatalf("tracks merged: %s", got)
	}
}
