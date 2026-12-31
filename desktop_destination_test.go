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
