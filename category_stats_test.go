package main

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestCategoryStatisticsUsesFullCatalog(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	report := buildCategoryStatistics(catalog, profile, "LOCATION_PARENT_PARIS")
	if len(report.Destinations) != 1 {
		t.Fatalf("unexpected destinations: %#v", report)
	}
	destination := report.Destinations[0]
	if destination.Name != "Paris" || destination.Totals.Total != 3 || destination.Totals.Completed != 1 || destination.Totals.Outstanding != 2 || math.Abs(destination.Totals.CompletionPercent-100.0/3) > 0.0001 {
		t.Fatalf("wrong totals: %#v", destination)
	}
	want := []CategoryStatistics{
		{Category: "assassination", Totals: ChallengeTotals{Total: 1, Outstanding: 1}},
		{Category: "discovery", Totals: ChallengeTotals{Total: 1, Outstanding: 1}},
		{Category: "feats", Totals: ChallengeTotals{Total: 1, Completed: 1, CompletionPercent: 100}},
	}
	if !reflect.DeepEqual(destination.Categories, want) {
		t.Fatalf("got %#v, want %#v", destination.Categories, want)
	}
	if report.Totals != buildOutstandingReport(catalog, profile, "LOCATION_PARENT_PARIS").Totals {
		t.Fatal("category and outstanding report totals disagree")
	}
}

func TestCategoryStatisticsKeepsGlobalsSeparateAndDeduplicatesModes(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	// The same category can appear in both destination and global sections.
	global := catalog.Challenges["global"]
	global.Category = "feats"
	global.Modes = []string{modeStory, modeContracts}
	catalog.Challenges["global"] = global
	report := buildCategoryStatistics(catalog, profile, "")
	if report.Totals.Total != 5 || report.Totals.Completed != 1 || report.Totals.Outstanding != 4 || report.Totals.CompletionPercent != 20 {
		t.Fatalf("shared challenge inflated totals: %#v", report.Totals)
	}
	if len(report.Destinations) != 3 || report.Destinations[0].Name != "Paris" || report.Destinations[1].Name != "Sapienza" || !report.Destinations[2].Global {
		t.Fatalf("wrong destination order: %#v", report.Destinations)
	}
	if report.Destinations[2].Categories[0].Totals != (ChallengeTotals{Total: 1, Outstanding: 1}) {
		t.Fatalf("global merged into destination: %#v", report.Destinations[2])
	}
	for _, destination := range report.Destinations {
		total, completed, outstanding := 0, 0, 0
		for _, category := range destination.Categories {
			total += category.Totals.Total
			completed += category.Totals.Completed
			outstanding += category.Totals.Outstanding
		}
		if total != destination.Totals.Total || completed != destination.Totals.Completed || outstanding != destination.Totals.Outstanding {
			t.Fatalf("category counts do not sum to destination: %#v", destination)
		}
	}
}

func TestCategoryStatisticsEmptyAndComplete(t *testing.T) {
	for _, destination := range []string{"", "LOCATION_PARENT_PARIS"} {
		report := buildCategoryStatistics(Catalog{}, PlayerProfile{}, destination)
		if report.Totals != (ChallengeTotals{}) {
			t.Fatalf("nonzero empty totals: %#v", report.Totals)
		}
		output := captureOutput(t, func() { printCategoryStatistics(report) })
		if !strings.Contains(output, "No challenges found") || strings.Contains(output, "NaN") {
			t.Fatal(output)
		}
	}
	catalog := Catalog{Challenges: map[string]ChallengeItem{"one": {DestinationId: "LOCATION_PARENT_PARIS"}}}
	profile := PlayerProfile{Extensions: Extensions{ChallengeProgression: Objectives{"one": {Completed: true}}}}
	report := buildCategoryStatistics(catalog, profile, "LOCATION_PARENT_PARIS")
	category := report.Destinations[0].Categories[0]
	if category.Category != "Uncategorized" || category.Totals != (ChallengeTotals{Total: 1, Completed: 1, CompletionPercent: 100}) {
		t.Fatalf("missing category or all-complete handling: %#v", category)
	}
}

func TestCategoryStatisticsOutput(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	report := buildCategoryStatistics(catalog, profile, "LOCATION_PARENT_PARIS")
	output := captureOutput(t, func() { printCategoryStatistics(report) })
	var rows []string
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) != "" {
			rows = append(rows, strings.Join(strings.Fields(line), " "))
		}
	}
	want := []string{
		"Challenge completion by category:", "Paris", "Category Completed Outstanding Total Completion",
		"assassination 0 1 1 0.0%", "discovery 0 1 1 0.0%", "feats 1 0 1 100.0%", "Total 1 2 3 33.3%",
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("got %q, want %q", rows, want)
	}
}

func TestSummaryDestinationFilterAppliesToEverySection(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{
		Locations: testLocations(),
		Challenges: map[string]ChallengeItem{
			"paris":    {DestinationId: "parent-paris", Modes: []string{modeStory}, Category: "feats"},
			"sapienza": {DestinationId: "parent-sapienza", Modes: []string{modeStory}, Category: "assassination"},
			"global":   {Type: "global", Modes: []string{modeContracts}, Category: "featured"},
		},
		Contracts: map[string]MissionMetadata{
			"custom":    {Id: "custom", Type: "usercreated", Location: "paris"},
			"other":     {Id: "other", Type: "usercreated", Location: "sapienza"},
			"series":    {Id: "series", Title: "Cross-destination series", Type: "arcade", Location: "sapienza", GroupDefinition: &ContractGroup{Order: []string{"level"}}},
			"level":     {Id: "level", Type: "arcade", Location: "paris", InGroup: "series"},
			"unrelated": {Id: "unrelated", Title: "Unrelated series", Type: "arcade", Location: "sapienza", GroupDefinition: &ContractGroup{Order: []string{"unrelated-level"}}},
		},
		Masteries: map[string]MasteryFile{"parent-paris": {MaxLevel: 20}, "parent-sapienza": {MaxLevel: 20}},
	}
	profile := PlayerProfile{Extensions: Extensions{
		ChallengeProgression:   Objectives{"paris": {Completed: true}},
		PeacockPlayedContracts: map[string]ContractHistory{"custom": {Completed: true}},
		Progression:            PlayerProgression{Locations: map[string]LocationMastery{"parent-paris": {Level: 7}, "parent-sapienza": {Level: 10}}},
	}}
	output := captureOutput(t, func() { printSummary(profile, catalog, "parent-paris") })
	for _, want := range []string{"Story: 1/1", "Known local/featured contracts completed: 1/1", "Cross-destination series", "parent-paris: 7/20", "Challenge completion by category:"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in:\n%s", want, output)
		}
	}
	for _, unwanted := range []string{"parent-sapienza", "Unrelated series", "Contracts: 0/1", "assassination", "featured  "} {
		if strings.Contains(output, unwanted) {
			t.Errorf("destination filter leaked %q:\n%s", unwanted, output)
		}
	}
	filtered := summaryCatalog(catalog, "parent-paris")
	delete(filtered.Challenges, "paris")
	if len(catalog.Challenges) != 3 {
		t.Fatal("summary filter mutated catalog")
	}
}
