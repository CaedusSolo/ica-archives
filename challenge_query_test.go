package main

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func queryFixture(t *testing.T) (Catalog, PlayerProfile) {
	t.Helper()
	useLocalization(t, map[string]string{
		"PARIS": "Paris, France", "SAPIENZA": "Sapienza, Italy", "MISSION": "The Showstopper",
		"NAME": "Poison target", "DESCRIPTION": "<li>Eliminate with lethal poison.</li>",
	})
	locations := testLocations()
	locations.Parents = map[string]LocationDefinition{
		"parent-paris": {DisplayNameLocKey: "PARIS"}, "parent-sapienza": {DisplayNameLocKey: "SAPIENZA"},
	}
	variant := LocationDefinition{Id: "paris-evening"}
	variant.Properties.ParentLocation = "parent-paris"
	locations.Children[variant.Id] = variant
	catalog := Catalog{
		Locations: locations,
		Contracts: map[string]MissionMetadata{
			"story":    {Id: "story", Title: "MISSION", Type: "mission", Location: "paris"},
			"variant":  {Id: "variant", Title: "Evening mission", Type: "mission", Location: "paris-evening"},
			"special":  {Id: "special", Title: "Excluded variant", Type: "flashback", Location: "paris-special"},
			"featured": {Id: "featured", Title: "Featured contract", Type: "featured", Location: "paris"},
			"other":    {Id: "other", Title: "World of Tomorrow", Type: "mission", Location: "sapienza"},
			"elusive":  {Id: "elusive", Title: "Elusive mission", Type: "elusive", Location: "paris"},
			"creation": {Id: "creation", Title: "Creation template", Type: "creation", Location: "paris"},
		},
		Challenges: map[string]ChallengeItem{
			"mission":   {Name: "NAME", Description: "DESCRIPTION", Category: "assassination", Type: "contract", DestinationId: "parent-paris", InclusionData: InclusionData{ContractIds: []string{"story"}}},
			"shared":    {Name: "Shared feat", Description: "Equip any disguise.", Category: "feats", Type: "parentlocation", LocationId: "parent-paris", ParentLocationId: "parent-paris"},
			"completed": {Name: "Completed feat", Category: "feats", Type: "contract", DestinationId: "parent-paris", InclusionData: InclusionData{ContractIds: []string{"story"}}},
			"variant":   {Name: "Variant feat", Category: "feats", Type: "location", LocationId: "paris-evening", ParentLocationId: "parent-paris"},
			"elsewhere": {Name: "Elsewhere", Category: "feats", Type: "contract", DestinationId: "parent-sapienza", InclusionData: InclusionData{ContractIds: []string{"other"}}},
			"global":    {Name: "Global classic", Category: "classic", Type: "global", InclusionData: InclusionData{ContractTypes: []string{"mission"}}},
			"raw":       {Name: "RAW_NAME", Description: "RAW_DESCRIPTION", Type: "contract", DestinationId: "parent-paris", InclusionData: InclusionData{ContractIds: []string{"story"}}},
			"elusive":   {Name: "Elusive feat", Category: "elusive", Type: "parentlocation", LocationId: "parent-paris", ParentLocationId: "parent-paris", Tags: []string{"elusive"}},
		},
	}
	catalog.index()
	return catalog, PlayerProfile{Extensions: Extensions{ChallengeProgression: Objectives{"completed": {Completed: true}}}}
}

func queryIDs(matches []ChallengeItem) []string {
	ids := make([]string, 0, len(matches))
	for _, match := range matches {
		ids = append(ids, match.Id)
	}
	slices.Sort(ids)
	return ids
}

func TestQueryChallengesFilters(t *testing.T) {
	catalog, _ := queryFixture(t)
	for _, tc := range []struct {
		name    string
		filters ChallengeFilters
		want    []string
	}{
		{"localized name", ChallengeFilters{Search: " POISON TARGET "}, []string{"mission"}},
		{"localized description", ChallengeFilters{Search: "LETHAL POISON"}, []string{"mission"}},
		{"raw fallback", ChallengeFilters{Search: "raw_description"}, []string{"raw"}},
		{"category", ChallengeFilters{Category: "FEATS"}, []string{"completed", "elsewhere", "shared", "variant"}},
		{"uncategorized", ChallengeFilters{Category: "Uncategorized"}, []string{"raw"}},
		{"shared mode", ChallengeFilters{Mode: "contracts"}, []string{"shared"}},
		{"mission applicability", ChallengeFilters{MissionID: "story"}, []string{"completed", "global", "mission", "raw", "shared"}},
		{"excluded parent", ChallengeFilters{MissionID: "special"}, []string{}},
		{"unknown contract", ChallengeFilters{MissionID: "missing"}, []string{}},
		{"destination", ChallengeFilters{DestinationID: "parent-paris"}, []string{"completed", "elusive", "mission", "raw", "shared", "variant"}},
		{"combined", ChallengeFilters{DestinationID: "parent-paris", MissionID: "story", Category: "feats", Mode: modeContracts, Search: "disguise"}, []string{"shared"}},
		{"no matches", ChallengeFilters{Search: "does not exist"}, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := queryIDs(queryChallenges(catalog, tc.filters))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestQueryChallengesStableOrderingAndMissingMetadata(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{Challenges: map[string]ChallengeItem{
		"z": {Name: "same"}, "a": {Name: "Same"}, "b": {Name: "Alpha"}, "unnamed": {},
	}}
	matches := queryChallenges(catalog, ChallengeFilters{Mode: "Unknown"})
	var order []string
	for _, challenge := range matches {
		order = append(order, challenge.Id)
	}
	if !reflect.DeepEqual(order, []string{"b", "a", "z", "unnamed"}) {
		t.Fatalf("unstable ordering: %v", order)
	}
	if got := queryIDs(queryChallenges(catalog, ChallengeFilters{Search: "unnamed"})); !reflect.DeepEqual(got, []string{"unnamed"}) {
		t.Fatalf("missing ID fallback: %v", got)
	}
	if catalog.Challenges["unnamed"].Id != "" {
		t.Fatal("query modified the catalog")
	}
}

func TestResolveChallengeFilters(t *testing.T) {
	catalog, _ := queryFixture(t)
	filters, err := resolveChallengeFilters(catalog, "parent-paris", ChallengeFilterInput{Search: " poison ", Mission: " the SHOWSTOPPER ", Category: "ASSASSINATION", Mode: "story"})
	want := ChallengeFilters{DestinationID: "parent-paris", MissionID: "story", Search: "poison", Category: "assassination", Mode: modeStory}
	if err != nil || filters != want {
		t.Fatalf("got %#v, %v; want %#v", filters, err, want)
	}
	for _, input := range []ChallengeFilterInput{{Mission: "no such mission"}, {Mission: "Creation template"}, {Mission: " "}, {Category: "wrong"}, {Mode: "wrong"}} {
		if _, err := resolveChallengeFilters(catalog, "", input); err == nil {
			t.Errorf("accepted invalid filter: %#v", input)
		}
	}
	if _, err := resolveMissionFilter(catalog, "parent-sapienza", "story"); err == nil || !strings.Contains(err.Error(), "not at") {
		t.Fatalf("accepted mismatched destination: %v", err)
	}
	catalog.Contracts["duplicate"] = MissionMetadata{Id: "duplicate", Title: "MISSION", Type: "mission", Location: "sapienza"}
	if _, err := resolveMissionFilter(catalog, "", "The Showstopper"); err == nil || !strings.Contains(err.Error(), "ambiguous") || !strings.Contains(err.Error(), "duplicate, story") {
		t.Fatalf("expected actionable ambiguity error: %v", err)
	}
	for _, input := range []string{"The Showstopper", "STORY"} {
		if id, err := resolveMissionFilter(catalog, "parent-paris", input); err != nil || id != "story" {
			t.Fatalf("failed to disambiguate %q: %q %v", input, id, err)
		}
	}
	// Missing localization remains usable as an exact title.
	catalog.Contracts["raw"] = MissionMetadata{Id: "raw", Title: "RAW_TITLE", Type: "mission", Location: "paris"}
	if id, err := resolveMissionFilter(catalog, "", "raw_title"); err != nil || id != "raw" {
		t.Fatalf("raw title failed: %q %v", id, err)
	}
}

func TestMissionFilterIncludesSeriesLevelsAtSelectedDestination(t *testing.T) {
	catalog, _ := queryFixture(t)
	catalog.Contracts["series"] = MissionMetadata{Id: "series", Title: "Arcade series", Type: "arcade", Location: "sapienza", GroupDefinition: &ContractGroup{Order: []string{"level", "missing"}}}
	catalog.Contracts["level"] = MissionMetadata{Id: "level", Title: "Arcade level", Type: "arcade", Location: "paris", InGroup: "series"}
	catalog.Challenges["series"] = ChallengeItem{Name: "Finish series", Type: "contract", DestinationId: "parent-paris", InclusionData: InclusionData{ContractIds: []string{"series"}}}
	filters, err := resolveChallengeFilters(catalog, "parent-paris", ChallengeFilterInput{Mission: "Arcade series"})
	if err != nil {
		t.Fatal(err)
	}
	if got := queryIDs(queryChallenges(catalog, filters)); !reflect.DeepEqual(got, []string{"series", "shared"}) {
		t.Fatalf("lost child-location applicability or included elusive challenges: %v", got)
	}
}

func TestFilteredOutstandingTotalsAndGrouping(t *testing.T) {
	catalog, profile := queryFixture(t)
	report := buildFilteredOutstandingReport(catalog, profile, ChallengeFilters{DestinationID: "parent-paris", MissionID: "story"})
	if report.Totals != (ChallengeTotals{Completed: 1, Total: 4, Outstanding: 3, CompletionPercent: 25}) {
		t.Fatalf("incorrect filtered totals: %#v", report.Totals)
	}
	groups := report.Destinations[0].Missions
	if len(groups) != 2 || groups[0].Name != "The Showstopper" || len(groups[0].Challenges) != 2 || groups[1].Name != "Destination-wide" || len(groups[1].Challenges) != 1 {
		t.Fatalf("lost mission/destination grouping: %#v", groups)
	}
	output := captureOutput(t, func() { printOutstandingReport(report) })
	for _, want := range []string{`mission="The Showstopper"`, "Totals apply to matching challenges.", "Completed:   1/4 (25.0%)", "Outstanding: 3", "Shared feat"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in:\n%s", want, output)
		}
	}
	for _, name := range []string{"Completed feat", "Variant feat", "Global classic", "Elsewhere"} {
		if strings.Contains(output, name) {
			t.Errorf("unexpected %q in:\n%s", name, output)
		}
	}
	// Completion status is applied after filtering, so matching completed records
	// contribute to totals even though they are absent from the outstanding rows.
	complete := buildFilteredOutstandingReport(catalog, profile, ChallengeFilters{Search: "Completed feat"})
	if complete.Totals.Total != 1 || complete.Totals.Completed != 1 || complete.Totals.Outstanding != 0 {
		t.Fatalf("lost completed match: %#v", complete.Totals)
	}
	if output := captureOutput(t, func() { printOutstandingReport(complete) }); !strings.Contains(output, "All challenges complete.") {
		t.Fatalf("wrong all-complete output: %s", output)
	}
	empty := buildFilteredOutstandingReport(catalog, profile, ChallengeFilters{DestinationID: "parent-paris", Search: "not found"})
	if output := captureOutput(t, func() { printOutstandingReport(empty) }); !strings.Contains(output, "No challenges match the selected filters.") || strings.Contains(output, "All challenges complete.") {
		t.Fatalf("wrong empty output: %s", output)
	}
}

func TestChallengeFiltersRequireOutstanding(t *testing.T) {
	for _, input := range []ChallengeFilterInput{{Search: "poison"}, {Mission: "story"}, {Category: "feats"}, {Mode: modeStory}} {
		if err := validateChallengeFilterFlags(false, input); err == nil || !strings.Contains(err.Error(), "requires --outstanding") {
			t.Errorf("accepted filters outside outstanding: %#v, %v", input, err)
		}
		if err := validateChallengeFilterFlags(true, input); err != nil {
			t.Errorf("rejected outstanding filter: %v", err)
		}
	}
	for _, input := range []ChallengeFilterInput{{Search: " "}, {Mission: " "}, {Category: " "}, {Mode: " "}} {
		if err := validateChallengeFilterFlags(true, input); err == nil {
			t.Errorf("accepted blank filter: %#v", input)
		}
	}
	if err := validateChallengeFilterFlags(false, ChallengeFilterInput{}); err != nil {
		t.Fatalf("rejected ordinary monitoring: %v", err)
	}
}
