package main

import (
	"reflect"
	"testing"
)

func TestDesktopDestinationUsesLocalizedPrimaryMission(t *testing.T) {
	useLocalization(t, map[string]string{
		"UI_LOCATION_PARENT_TEST_CITY": "Test Island", "UI_LOCATION_PARENT_TEST_COUNTRY": "Test Sea",
		"PRIMARY_NAME": "Primary mission", "PRIMARY_DESC": "Welcome, 47.<br><br>A &amp; B.<p>Stay alert.</p>",
		"LOCATION_DESC": "An in-game location description.",
	})
	home := t.TempDir()
	writeFixture(t, home, "peacock/static/LocationsData.json", `{"parents":{"parent":{"DisplayNameLocKey":"UI_LOCATION_PARENT_TEST_NAME"}},"children":{"first":{"Properties":{"ParentLocation":"parent","Order":5}},"later":{"Properties":{"ParentLocation":"parent","Order":20}}}}`)
	path := writeFixture(t, home, "mission.json", `{"Metadata":{"Id":"main","Title":"PRIMARY_NAME","Description":"PRIMARY_DESC","Type":"mission","Location":"first"}}`)
	mission, err := loadMissionFile(path)
	if err != nil {
		t.Fatal(err)
	}
	catalog := Catalog{Locations: loadLocations(home), Contracts: map[string]MissionMetadata{
		"main":     mission.Metadata,
		"later":    {Id: "aaa", Title: "Later mission", Description: "Wrong description", Type: "mission", Location: "later"},
		"elusive":  {Id: "000", Title: "Elusive target", Type: "elusive", Location: "first"},
		"creation": {Id: "001", Title: "Creation template", Type: "creation", Location: "first"},
	}}
	stats := DestinationCategoryStatistics{ID: "parent", Name: "Test Island, Test Sea"}
	for range 20 {
		got := desktopDestination(stats, catalog, PlayerProgression{})
		if got.DisplayTitle != "Test Island" || got.Country != "Test Sea" || got.Mission != "Primary mission" || got.DescriptionSource != "Mission briefing" {
			t.Fatalf("wrong destination metadata: %#v", got)
		}
		if got.Description != "Welcome, 47.\n\nA & B.\nStay alert." {
			t.Fatalf("wrong plain-text briefing: %q", got.Description)
		}
	}
	parent := catalog.Locations.Parents["parent"]
	parent.DescriptionLocKey = "LOCATION_DESC"
	catalog.Locations.Parents["parent"] = parent
	got := desktopDestination(stats, catalog, PlayerProgression{})
	if got.DescriptionSource != "Location overview" || got.Description != "An in-game location description." {
		t.Fatalf("explicit map description must take precedence: %#v", got)
	}
	parent.DescriptionLocKey = "UNTRANSLATED_LOCATION_DESCRIPTION"
	catalog.Locations.Parents["parent"] = parent
	if got := desktopDestination(stats, catalog, PlayerProgression{}); got.Description != parent.DescriptionLocKey {
		t.Fatal("untranslated source description was lost")
	}
}

func TestDesktopParisPrefersShowstopperOverHolidayHoarders(t *testing.T) {
	useLocalization(t, map[string]string{
		"UI_CONTRACT_PEACOCK_TITLE":         "The Showstopper",
		"UI_CONTRACT_PEACOCK_DESC":          "Main mission briefing.<br>Paris objectives.",
		"UI_CONTRACT_PARISNOEL_TITLE":       "Holiday Hoarders",
		"UI_CONTRACT_PARISNOEL_DESCRIPTION": "Seasonal mission briefing.",
	})
	home := t.TempDir()
	writeFixture(t, home, "peacock/static/LocationsData.json", `{"parents":{"LOCATION_PARENT_PARIS":{}},"children":{"LOCATION_PARIS":{"Properties":{"ParentLocation":"LOCATION_PARENT_PARIS","Order":15}},"LOCATION_PARIS_NOEL":{"Properties":{"ParentLocation":"LOCATION_PARENT_PARIS","Order":0}}}}`)
	writeFixture(t, home, "peacock/contractdata/PARIS/THESHOWSTOPPER.json", `{"Metadata":{"Id":"00000000-0000-0000-0000-000000000200","Title":"UI_CONTRACT_PEACOCK_TITLE","Description":"UI_CONTRACT_PEACOCK_DESC","Type":"mission","Location":"LOCATION_PARIS"}}`)
	writeFixture(t, home, "peacock/contractdata/PARIS/HOLIDAYHOARDERS.json", `{"Metadata":{"Id":"4e45e91a-94ca-4d89-89fc-1b250e608e73","Title":"UI_CONTRACT_PARISNOEL_TITLE","Description":"UI_CONTRACT_PARISNOEL_DESCRIPTION","Type":"flashback","Location":"LOCATION_PARIS_NOEL"}}`)
	catalog := Catalog{Locations: loadLocations(home), Contracts: loadMissions(home)}
	stats := DestinationCategoryStatistics{ID: "LOCATION_PARENT_PARIS", Name: "Paris"}
	for range 20 {
		got := desktopDestination(stats, catalog, PlayerProgression{})
		if got.Mission != "The Showstopper" || got.Description != "Main mission briefing.\nParis objectives." || got.DescriptionSource != "Mission briefing" {
			t.Fatalf("Paris must use The Showstopper title and briefing: %#v", got)
		}
	}
	delete(catalog.Contracts, "00000000-0000-0000-0000-000000000200")
	got := desktopDestination(stats, catalog, PlayerProgression{})
	if got.Mission != "Holiday Hoarders" || got.Description != "Seasonal mission briefing." {
		t.Fatalf("flashback should remain available as a fallback: %#v", got)
	}
}

func TestDesktopDestinationMasteryTracksAndMissingData(t *testing.T) {
	catalog := Catalog{Masteries: map[string]MasteryFile{
		"normal": {LocationId: "normal", MaxLevel: 20},
		"sniper": {LocationId: "sniper", MaxLevel: 20, SubPackages: []MasterySubPackage{{Id: "rifle47", Label: "47", MaxLevel: 20}, {Id: "knight", Label: "Knight", MaxLevel: 20}}},
	}}
	progression := PlayerProgression{Locations: map[string]LocationMastery{
		"normal": {Level: 8, Xp: 12345},
		"sniper": {Tracks: map[string]MasteryLevel{"rifle47": {Level: 5, Xp: 4567}}},
	}}
	got := desktopDestination(DestinationCategoryStatistics{ID: "normal", Name: "Island, Sea"}, catalog, progression)
	want := []DesktopMasteryTrack{{ID: "normal", Label: "Destination mastery", Level: 8, MaxLevel: 20, XP: 12345, Known: true}}
	if !reflect.DeepEqual(got.MasteryTracks, want) || got.DisplayTitle != "Island" || got.Country != "Sea" || got.Description != "" {
		t.Fatalf("incorrect normal mastery or fallback: %#v", got)
	}
	got = desktopDestination(DestinationCategoryStatistics{ID: "sniper"}, catalog, progression)
	if len(got.MasteryTracks) != 2 || got.MasteryTracks[0].Label != "47" || got.MasteryTracks[0].Level != 5 || got.MasteryTracks[1].Known {
		t.Fatalf("rifle mastery combined or missing progress invented: %#v", got.MasteryTracks)
	}
	got = desktopDestination(DestinationCategoryStatistics{ID: "normal"}, catalog, PlayerProgression{})
	if len(got.MasteryTracks) != 1 || got.MasteryTracks[0].Known || got.Mastery != "Unknown" {
		t.Fatalf("missing profile progress should be unknown: %#v", got)
	}
	for _, stats := range []DestinationCategoryStatistics{{ID: "absent"}, {ID: "normal", Global: true}} {
		if got := desktopDestination(stats, catalog, progression); len(got.MasteryTracks) != 0 {
			t.Fatalf("unexpected mastery: %#v", got)
		}
	}
}

func TestDesktopDestinationsFollowCampaignThenSniperOrder(t *testing.T) {
	// Peacock orders Sniper maps before HITMAN 3 and the tutorial before Paris.
	// The desktop deliberately groups these outside the Paris-to-Carpathian run.
	locations := LocationIndex{Parents: map[string]LocationDefinition{}}
	campaign := []struct {
		id    string
		order int
	}{
		{"PARIS", 20}, {"COASTALTOWN", 30}, {"MARRAKECH", 40}, {"BANGKOK", 50},
		{"COLORADO", 60}, {"HOKKAIDO", 70}, {"NEWZEALAND", 80}, {"MIAMI", 90},
		{"COLOMBIA", 100}, {"MUMBAI", 110}, {"NORTHAMERICA", 120}, {"ROCKY", 125},
		{"NORTHSEA", 130}, {"GREEDY", 140}, {"OPULENT", 150}, {"GOLDEN", 300},
		{"ANCESTRAL", 310}, {"EDGY", 320}, {"WET", 330}, {"ELEGANT", 340},
		{"TRAPPED", 350}, {"AUSTRIA", 200}, {"SALTY", 210}, {"CAGED", 220},
		{"ICA_FACILITY", 10}, {"SNUG", 1100},
	}
	var destinations []DesktopDestination
	var want []string
	for _, item := range campaign {
		id := "LOCATION_PARENT_" + item.id
		location := LocationDefinition{Id: id}
		location.Properties.Order = item.order
		locations.Parents[id] = location
		// Names must not override campaign order, even when untranslated.
		destinations = append([]DesktopDestination{{DestinationCategoryStatistics: DestinationCategoryStatistics{ID: id, Name: item.id}}}, destinations...)
		want = append(want, id)
	}
	destinations = append(destinations,
		DesktopDestination{DestinationCategoryStatistics: DestinationCategoryStatistics{ID: "global", Name: "A global", Global: true}},
		DesktopDestination{DestinationCategoryStatistics: DestinationCategoryStatistics{ID: "unknown-z", Name: "Unknown"}},
		DesktopDestination{DestinationCategoryStatistics: DestinationCategoryStatistics{ID: "unknown-a", Name: "Unknown"}},
	)
	want = append(want, "unknown-a", "unknown-z", "global")
	sortDesktopDestinations(destinations, locations)
	var got []string
	for _, destination := range destinations {
		got = append(got, destination.ID)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("destination order = %v, want %v", got, want)
	}
}
