package main

import (
	"strings"
	"testing"
)

func sniperOutputFixture(t *testing.T) (Catalog, PlayerProfile, PlayerProfile) {
	t.Helper()
	useLocalization(t, map[string]string{
		"NAME": "A clean shot", "DESC": "<li>Complete the objective.</li>", "PORT": "Hantu Port, Singapore",
	})
	catalog := Catalog{
		Challenges: map[string]ChallengeItem{},
		Contracts: map[string]MissionMetadata{"mission": {
			Id: "mission", Title: "The Pen and the Sword", Type: "sniper", Location: "port",
			CharacterSetup: []CharacterSetup{{Mode: "singleplayer", Characters: []SniperCharacter{{Name: "47", MandatoryLoadout: []string{"rifle"}}}}},
		}},
		Locations: LocationIndex{Parents: map[string]LocationDefinition{"port": {DisplayNameLocKey: "PORT"}}},
		Masteries: map[string]MasteryFile{"port": {SubPackages: []MasterySubPackage{
			{Id: "rifle", Label: "47", MaxLevel: 20}, {Id: "other", Label: "Knight", MaxLevel: 20},
		}}},
	}
	for _, id := range []string{"a", "b"} {
		catalog.Challenges[id] = ChallengeItem{
			Id: id, Name: "NAME", Description: "DESC", Category: "assassination", Type: "contract",
			Location: "Hantu Port, Singapore", DestinationId: "port", ParentLocationId: "port", Modes: []string{modeSniper},
			InclusionData: InclusionData{ContractIds: []string{"mission"}},
		}
	}
	before := PlayerProfile{Extensions: Extensions{
		ChallengeProgression: Objectives{"a": {}, "b": {}},
		Progression:          PlayerProgression{Locations: map[string]LocationMastery{"port": {Tracks: map[string]MasteryLevel{"rifle": {Level: 1}, "other": {Level: 8}}}}},
	}}
	after := PlayerProfile{Extensions: Extensions{
		ChallengeProgression: Objectives{"a": {Completed: true}, "b": {}},
		Progression:          PlayerProgression{Locations: map[string]LocationMastery{"port": {Tracks: map[string]MasteryLevel{"rifle": {Level: 2}, "other": {Level: 8}}}}},
	}}
	return catalog, before, after
}

func TestSniperChallengeOutputLayout(t *testing.T) {
	catalog, before, after := sniperOutputFixture(t)
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	want := "Completed:   A clean shot\n" +
		"Description: Complete the objective.\n" +
		"Mission:     The Pen and the Sword\n" +
		"Mode:        Sniper Assassin\n" +
		"Location:    Hantu Port\n" +
		"Category:    assassination\n" +
		"Mastery:     2/20\n" +
		"Progress:    1/2\n\n"
	if output != want {
		t.Fatalf("got:\n%s\nwant:\n%s", output, want)
	}
}

func TestSniperMasteryOnlyOutputLayout(t *testing.T) {
	catalog, before, after := sniperOutputFixture(t)
	after.Extensions.ChallengeProgression = before.Extensions.ChallengeProgression
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	want := "Updated:     Sniper mastery (47)\n" +
		"Mission:     The Pen and the Sword\n" +
		"Location:    Hantu Port\n" +
		"Mastery:     2/20\n" +
		"Progress:    0/2\n\n"
	if output != want {
		t.Fatalf("got:\n%s\nwant:\n%s", output, want)
	}
}

func TestSniperBatchIncrementsAndNoDuplicateMastery(t *testing.T) {
	catalog, before, after := sniperOutputFixture(t)
	after.Extensions.ChallengeProgression["b"] = ObjectiveStatus{Completed: true}
	output := captureOutput(t, func() { printTestProfileChanges(before, after, catalog) })
	if strings.Count(output, "Completed:") != 2 || strings.Count(output, "Mastery:     2/20") != 2 || strings.Contains(output, "Updated:") {
		t.Fatalf("duplicate or incomplete notifications:\n%s", output)
	}
	first, second := strings.Index(output, "Progress:    1/2"), strings.Index(output, "Progress:    2/2")
	if first < 0 || second <= first {
		t.Fatalf("wrong count order:\n%s", output)
	}
}

func TestSniperTrackSelection(t *testing.T) {
	catalog, before, after := sniperOutputFixture(t)
	challenge := catalog.Challenges["a"]
	if got := changedSniperTrack(challenge, before.Extensions.Progression, before.Extensions.Progression, catalog); got != "rifle" {
		t.Fatalf("singleplayer fallback: %s", got)
	}
	after.Extensions.Progression.Locations["port"].Tracks["other"] = MasteryLevel{Level: 9}
	if got := changedSniperTrack(challenge, before.Extensions.Progression, after.Extensions.Progression, catalog); got != "" {
		t.Fatalf("guessed track for ambiguous changes: %s", got)
	}
	if got := formatSniperMastery(challenge, "", after.Extensions.Progression, catalog.Masteries); got != "47: 2/20; Knight: 9/20" {
		t.Fatalf("ambiguous mastery: %s", got)
	}
	after.Extensions.Progression.Locations["port"].Tracks["rifle"] = MasteryLevel{Level: 1}
	if got := changedSniperTrack(challenge, before.Extensions.Progression, after.Extensions.Progression, catalog); got != "other" {
		t.Fatalf("changed rifle ignored: %s", got)
	}
}
