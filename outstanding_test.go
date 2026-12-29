package main

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func outstandingFixture(t *testing.T) (Catalog, PlayerProfile) {
	t.Helper()
	useLocalization(t, map[string]string{"NAME": "A challenge", "DESCRIPTION": "<li>First objective.</li><li>Second objective.</li>"})
	catalog := Catalog{
		Challenges: map[string]ChallengeItem{
			"done":      {Name: "Already complete", DestinationId: "LOCATION_PARENT_PARIS", Category: "feats"},
			"pending":   {Name: "NAME", Description: "DESCRIPTION", Type: "contract", DestinationId: "LOCATION_PARENT_PARIS", Category: "assassination", InclusionData: InclusionData{ContractIds: []string{"mission"}}, Modes: []string{modeContracts, modeStory}},
			"unseen":    {Name: "UNKNOWN_NAME", Description: "UNKNOWN_DESCRIPTION", Type: "location", ParentLocationId: "LOCATION_PARENT_PARIS", Category: "discovery"},
			"elsewhere": {Name: "Elsewhere", DestinationId: "LOCATION_PARENT_COASTALTOWN", Category: "feats"},
			"global":    {Name: "Global challenge", Type: "global", DestinationId: "LOCATION_PARENT_PARIS", Category: "classic", PackageLocations: []string{"LOCATION_PARENT_PARIS", "LOCATION_PARENT_COASTALTOWN"}},
		},
		Contracts: map[string]MissionMetadata{"mission": {Id: "mission", Title: "The Showstopper"}},
	}
	profile := PlayerProfile{Extensions: Extensions{ChallengeProgression: Objectives{
		"done": {Completed: true}, "pending": {}, "unknown-profile-id": {Completed: true},
	}}}
	return catalog, profile
}

func TestOutstandingReportFiltersAndCounts(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	report := buildOutstandingReport(catalog, profile, "LOCATION_PARENT_PARIS")
	if report.Totals.Total != 3 || report.Totals.Completed != 1 || report.Totals.Outstanding != 2 || math.Abs(report.Totals.CompletionPercent-100.0/3) > 0.0001 {
		t.Fatalf("wrong totals: %#v", report.Totals)
	}
	if len(report.Destinations) != 1 {
		t.Fatalf("wrong destinations: %#v", report.Destinations)
	}
	destination := report.Destinations[0]
	if destination.ID != "LOCATION_PARENT_PARIS" || destination.Name != "Paris" || destination.Totals != report.Totals || len(destination.Missions) != 2 {
		t.Fatalf("wrong destination: %#v", destination)
	}
	entry := destination.Missions[0].Challenges[0]
	if entry.ID != "pending" || entry.Name != "A challenge" || entry.Description != "First objective. Second objective." || entry.Mission != "The Showstopper" || entry.DestinationID != destination.ID {
		t.Fatalf("wrong entry: %#v", entry)
	}
	if !reflect.DeepEqual(entry.Modes, []string{modeContracts, modeStory}) || !reflect.DeepEqual(entry.MissionIDs, []string{"mission"}) {
		t.Fatalf("lost associations: %#v", entry)
	}
	unseen := destination.Missions[1].Challenges[0]
	if unseen.ID != "unseen" || unseen.Name != "UNKNOWN_NAME" || unseen.Description != "UNKNOWN_DESCRIPTION" {
		t.Fatalf("missing-entry/localization fallback: %#v", unseen)
	}
	// The report owns its slices, so future UI edits cannot mutate the catalog.
	entry.Modes[0], entry.MissionIDs[0] = "changed", "changed"
	if catalog.Challenges["pending"].Modes[0] != modeContracts || catalog.Challenges["pending"].InclusionData.ContractIds[0] != "mission" {
		t.Fatal("report aliases catalog slices")
	}
}

func TestOutstandingReportGlobalSeparation(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	report := buildOutstandingReport(catalog, profile, "")
	if report.Totals.Total != 5 || report.Totals.Completed != 1 || report.Totals.Outstanding != 4 || len(report.Destinations) != 3 {
		t.Fatalf("shared/global challenges counted twice: %#v", report)
	}
	if report.Destinations[0].Name != "Paris" || report.Destinations[1].Name != "Sapienza" || !report.Destinations[2].Global || report.Destinations[2].Totals.Total != 1 {
		t.Fatalf("wrong grouping: %#v", report.Destinations)
	}
}

func TestOutstandingReportSortAndFallbacks(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{Challenges: map[string]ChallengeItem{
		"z":       {Name: "same", Category: "feats", DestinationId: "LOCATION_PARENT_PARIS"},
		"a":       {Name: "Same", Category: "feats", DestinationId: "LOCATION_PARENT_PARIS"},
		"b":       {Name: "Alpha", Category: "feats", DestinationId: "LOCATION_PARENT_PARIS"},
		"unnamed": {},
	}}
	report := buildOutstandingReport(catalog, PlayerProfile{}, "")
	entries := report.Destinations[0].Missions[0].Challenges
	if entries[0].ID != "b" || entries[1].ID != "a" || entries[2].ID != "z" {
		t.Fatalf("unstable name/ID ordering: %#v", entries)
	}
	unassigned := report.Destinations[1]
	if unassigned.Name != "Unassigned" || unassigned.Missions[0].Challenges[0].Category != "Uncategorized" || unassigned.Missions[0].Challenges[0].Name != "unnamed" {
		t.Fatalf("lost unresolved challenge: %#v", unassigned)
	}
}

func TestResolveDestination(t *testing.T) {
	catalog, _ := outstandingFixture(t)
	useLocalization(t, map[string]string{"PARIS": "Paris, France"})
	catalog.Locations.Parents = map[string]LocationDefinition{"LOCATION_PARENT_PARIS": {DisplayNameLocKey: "PARIS"}}
	for _, input := range []string{"Paris", " paris ", "PARIS, FRANCE", "location_parent_paris"} {
		got, err := resolveDestination(input, catalog)
		if err != nil || got != "LOCATION_PARENT_PARIS" {
			t.Errorf("%q: %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "  ", "not a destination", "Global"} {
		if _, err := resolveDestination(input, catalog); err == nil {
			t.Errorf("accepted invalid destination %q", input)
		}
	}
	useLocalization(t, map[string]string{"ONE": "Same, Country A", "TWO": "Same, Country B"})
	ambiguous := Catalog{Locations: LocationIndex{Parents: map[string]LocationDefinition{"one": {DisplayNameLocKey: "ONE"}, "two": {DisplayNameLocKey: "TWO"}}}}
	if _, err := resolveDestination("Same", ambiguous); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguity, got %v", err)
	}
	if id, err := resolveDestination("Same, Country B", ambiguous); err != nil || id != "two" {
		t.Fatalf("full name did not disambiguate: %q, %v", id, err)
	}
}

func TestOutstandingReportOutput(t *testing.T) {
	catalog, profile := outstandingFixture(t)
	delete(catalog.Challenges, "unseen")
	report := buildOutstandingReport(catalog, profile, "LOCATION_PARENT_PARIS")
	output := captureOutput(t, func() { printOutstandingReport(report) })
	want := "Paris\nCompleted:   1/2 (50.0%)\nOutstanding: 1\n\nMission: The Showstopper\n\nA challenge\n  First objective. Second objective.\n  Category: assassination\n\n"
	if output != want {
		t.Fatalf("got:\n%s\nwant:\n%s", output, want)
	}
	profile.Extensions.ChallengeProgression["pending"] = ObjectiveStatus{Completed: true}
	report = buildOutstandingReport(catalog, profile, "LOCATION_PARENT_PARIS")
	output = captureOutput(t, func() { printOutstandingReport(report) })
	if !strings.Contains(output, "2/2 (100.0%)") || !strings.Contains(output, "All challenges complete.") || strings.Contains(output, "A challenge") {
		t.Fatalf("all-complete output: %s", output)
	}
}

func TestOutstandingEmptyCatalog(t *testing.T) {
	for _, destination := range []string{"", "LOCATION_PARENT_PARIS"} {
		report := buildOutstandingReport(Catalog{}, PlayerProfile{}, destination)
		if report.Totals != (ChallengeTotals{}) {
			t.Fatalf("empty totals: %#v", report.Totals)
		}
		output := captureOutput(t, func() { printOutstandingReport(report) })
		if !strings.Contains(output, "No challenges found") || strings.Contains(output, "NaN") || strings.Contains(output, "All challenges complete") {
			t.Fatalf("empty output: %s", output)
		}
	}
}

func TestReportFlags(t *testing.T) {
	for _, tc := range []struct {
		summary, outstanding, history bool
		destination                   string
		wantError                     bool
	}{
		{false, false, false, "", false}, {true, false, false, "", false}, {false, true, false, "", false},
		{false, true, false, "Paris", false}, {true, true, false, "", true}, {false, false, false, "Paris", true}, {true, false, false, "Paris", false},
		{false, false, true, "", false}, {false, false, true, "Paris", false},
		{true, false, true, "", true}, {false, true, true, "", true}, {true, true, true, "", true},
	} {
		if err := validateReportFlags(tc.summary, tc.outstanding, tc.history, tc.destination); (err != nil) != tc.wantError {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestOutstandingUsesPeacockLocalizationAndPreservesMissingKeys(t *testing.T) {
	home := t.TempDir()
	base := writeFixture(t, home, "localization.json", `{"data":[{"hash":3421780262,"text":"Base title"}]}`)
	writeFixture(t, home, "peacock/resources/locale.json", `{"english":{"UI_PEACOCK_BLUEBERRYBUSH":"The PurpleKey Peril","UI_COMPLETE_ALL":"Complete all levels in this Escalation contract."}}`)
	lookup, err := loadLocalization(home, base)
	if err != nil {
		t.Fatal(err)
	}
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	localization_lookup = lookup
	catalog := Catalog{
		Challenges: map[string]ChallengeItem{
			"escalation": {Name: "UI_PEACOCK_BLUEBERRYBUSH", Description: "UI_COMPLETE_ALL", Type: "contract", DestinationId: "LOCATION_PARENT_COASTALTOWN", Category: "escalation", InclusionData: InclusionData{ContractIds: []string{"mission"}}},
			"football":   {Name: "UI_CHALLENGES_SAPIENZA_FOOTBALL_NAME", Description: "UI_CHALLENGES_SAPIENZA_FOOTBALL_DESC", Type: "location", DestinationId: "LOCATION_PARENT_COASTALTOWN", Category: "feats"},
		},
		Contracts: map[string]MissionMetadata{"mission": {Id: "mission", Title: "UI_PEACOCK_BLUEBERRYBUSH"}},
	}
	report := buildOutstandingReport(catalog, PlayerProfile{}, "LOCATION_PARENT_COASTALTOWN")
	output := captureOutput(t, func() { printOutstandingReport(report) })
	for _, want := range []string{"The PurpleKey Peril", "Mission: The PurpleKey Peril", "Complete all levels", "UI_CHALLENGES_SAPIENZA_FOOTBALL_NAME", "UI_CHALLENGES_SAPIENZA_FOOTBALL_DESC", "Mission: Destination-wide"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in:\n%s", want, output)
		}
	}
	if strings.Contains(output, "UI_PEACOCK_BLUEBERRYBUSH") || strings.Contains(output, "Name unavailable") || strings.Contains(output, "Description unavailable") {
		t.Fatalf("incorrect localization fallback:\n%s", output)
	}
}

func TestOutstandingGroupsByMissionAcrossCategories(t *testing.T) {
	useLocalization(t, nil)
	catalog := Catalog{
		Contracts: map[string]MissionMetadata{
			"world": {Id: "world", Title: "World of Tomorrow"},
			"icon":  {Id: "icon", Title: "The Icon"},
		},
		Challenges: map[string]ChallengeItem{
			"world-z":     {Name: "Zulu", Type: "contract", Category: "assassination", InclusionData: InclusionData{ContractIds: []string{"world"}}},
			"world-a":     {Name: "Alpha", Type: "contract", Category: "feats", InclusionData: InclusionData{ContractIds: []string{"world"}}},
			"icon":        {Name: "Icon challenge", Type: "contract", Category: "feats", InclusionData: InclusionData{ContractIds: []string{"icon"}}},
			"shared-a":    {Name: "Shared A", Type: "contract", InclusionData: InclusionData{ContractIds: []string{"world", "icon", "world"}}},
			"shared-b":    {Name: "Shared B", Type: "contract", InclusionData: InclusionData{ContractIds: []string{"icon", "world"}}},
			"destination": {Name: "Discovery", Type: "location", Category: "discovery"},
		},
	}
	for id, challenge := range catalog.Challenges {
		challenge.DestinationId = "LOCATION_PARENT_COASTALTOWN"
		catalog.Challenges[id] = challenge
	}
	report := buildOutstandingReport(catalog, PlayerProfile{}, "LOCATION_PARENT_COASTALTOWN")
	groups := report.Destinations[0].Missions
	if len(groups) != 4 || report.Totals.Total != 6 || report.Totals.Outstanding != 6 {
		t.Fatalf("wrong totals/groups: %#v", report)
	}
	var names []string
	for _, group := range groups {
		names = append(names, group.Name)
	}
	if !reflect.DeepEqual(names, []string{"The Icon", "The Icon; World of Tomorrow", "World of Tomorrow", "Destination-wide"}) {
		t.Fatalf("wrong mission order: %v", names)
	}
	if len(groups[1].Challenges) != 2 || !reflect.DeepEqual(groups[1].MissionIDs, []string{"icon", "world"}) {
		t.Fatalf("shared associations split or duplicated: %#v", groups[1])
	}
	world := groups[2].Challenges
	if len(world) != 2 || world[0].Name != "Alpha" || world[1].Name != "Zulu" || world[0].Category != "feats" || world[1].Category != "assassination" {
		t.Fatalf("category split a mission group: %#v", world)
	}
	if !reflect.DeepEqual(catalog.Challenges["shared-a"].InclusionData.ContractIds, []string{"world", "icon", "world"}) {
		t.Fatal("query mutated the catalog")
	}
	output := captureOutput(t, func() { printOutstandingReport(report) })
	if strings.Count(output, "Mission: World of Tomorrow\n") != 1 || strings.Count(output, "Mission: The Icon\n") != 1 || !strings.Contains(output, "Category: assassination") {
		t.Fatalf("wrong mission headings:\n%s", output)
	}
}

func TestOutstandingLocationVariantsGroupWithTheirMissions(t *testing.T) {
	useLocalization(t, nil)
	parent := "LOCATION_PARENT_COASTALTOWN"
	catalog := Catalog{
		Challenges: make(map[string]ChallengeItem),
		Contracts:  make(map[string]MissionMetadata),
		Locations:  LocationIndex{Children: make(map[string]LocationDefinition)},
	}
	for _, variant := range []struct{ id, title, location, kind string }{
		{"world", "World of Tomorrow", "base", "mission"},
		{"icon", "The Icon", "movieset", "flashback"},
		{"landslide", "Landslide", "night", "flashback"},
		{"author", "The Author", "ebola", "campaign"},
	} {
		location := LocationDefinition{}
		location.Properties.ParentLocation = parent
		catalog.Locations.Children[variant.location] = location
		catalog.Contracts[variant.id] = MissionMetadata{Id: variant.id, Title: variant.title, Type: variant.kind, Location: variant.location}
		catalog.Challenges[variant.id+"-location"] = ChallengeItem{Name: "Hold My Hair", Type: "location", LocationId: variant.location, ParentLocationId: parent, Category: "assassination"}
		catalog.Challenges[variant.id+"-contract"] = ChallengeItem{Name: "Specific challenge", Type: "contract", ParentLocationId: parent, InclusionData: InclusionData{ContractIds: []string{variant.id}}}
	}
	for _, kind := range []string{"creation", "elusive", "arcade", "escalation", "usercreated", "featured", "orbis"} {
		catalog.Contracts[kind] = MissionMetadata{Id: kind, Title: "Other " + kind, Type: kind, Location: "base"}
	}
	catalog.Challenges["discovery"] = ChallengeItem{Name: "Discover Sapienza", Type: "parentlocation", LocationId: parent, ParentLocationId: parent}
	catalog.Challenges["elusive-milestone"] = ChallengeItem{Name: "Elusive Target - Sapienza", Type: "location", LocationId: "base", ParentLocationId: parent, Tags: []string{"elusive"}, InclusionData: InclusionData{ContractTypes: []string{"elusive"}}}
	report := buildOutstandingReport(catalog, PlayerProfile{}, parent)
	groups := report.Destinations[0].Missions
	if len(groups) != 5 || report.Totals.Total != 10 || report.Totals.Outstanding != 10 {
		t.Fatalf("wrong groups/totals: %#v", report)
	}
	for _, group := range groups {
		if len(group.Challenges) != 2 {
			t.Fatalf("misplaced challenge: %#v", group)
		}
		if group.Name == "Destination-wide" {
			for _, challenge := range group.Challenges {
				if challenge.Name == "Hold My Hair" {
					t.Fatal("map variant still destination-wide")
				}
			}
			continue
		}
		if group.Challenges[0].Name != "Hold My Hair" || group.Challenges[1].Name != "Specific challenge" {
			t.Fatalf("location and contract challenges separated: %#v", group)
		}
	}
	if len(catalog.Challenges["world-location"].InclusionData.ContractIds) != 0 {
		t.Fatal("display grouping mutated applicability")
	}
}
