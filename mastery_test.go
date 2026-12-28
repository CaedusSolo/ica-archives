package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMasteryPackages(t *testing.T) {
	home := t.TempDir()
	files := map[string]string{
		"PARIS/_PARIS_MASTERY.json":         `{"GameVersions":["h3"],"LocationId":"LOCATION_PARENT_PARIS","Drops":[{"Level":2}]}`,
		"PARIS/_H2_PARIS_MASTERY.json":      `{"GameVersions":["h2"],"LocationId":"LOCATION_PARENT_PARIS","MaxLevel":99}`,
		"HAWKESBAY/_HAWKESBAY_MASTERY.json": `{"GameVersions":["h3"],"LocationId":"LOCATION_PARENT_NEWZEALAND","MaxLevel":5}`,
		"FACILITY/_FACILITY_MASTERY.json":   `{"GameVersions":["h3"],"LocationId":"LOCATION_PARENT_ICA_FACILITY","MaxLevel":4,"Drops":[]}`,
	}
	for name, contents := range files {
		path := filepath.Join(home, "peacock", "contractdata", name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	masteries := loadMasteries(home)
	for location, want := range map[string]int{
		"LOCATION_PARENT_PARIS": 20, "LOCATION_PARENT_NEWZEALAND": 5, "LOCATION_PARENT_ICA_FACILITY": 4,
	} {
		if got := masteries[location].MaxLevel; got != want {
			t.Errorf("%s: got %d, want %d", location, got, want)
		}
	}
}

func TestProfileMasteryProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	// Include sniper's nested mastery shape: it must not prevent loading destinations.
	contents := `{"Extensions":{"ChallengeProgression":{},"progression":{"Locations":{
		"LOCATION_PARENT_PARIS":{"Level":14,"Xp":78000},
		"LOCATION_PARENT_AUSTRIA":{"SNIPER":{"Level":1}}
	}}}}`
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	profile, err := loadPlayerProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	masteries := map[string]MasteryFile{
		"LOCATION_PARENT_PARIS":      {LocationId: "LOCATION_PARENT_PARIS", MaxLevel: 20},
		"LOCATION_PARENT_NEWZEALAND": {LocationId: "LOCATION_PARENT_NEWZEALAND", MaxLevel: 5},
	}
	cases := []struct {
		name      string
		challenge ChallengeItem
		want      string
	}{
		{"parent destination", ChallengeItem{ParentLocationId: "LOCATION_PARENT_PARIS", LocationId: "LOCATION_PARIS"}, "14/20"},
		{"file metadata fallback", ChallengeItem{DestinationId: "LOCATION_PARENT_PARIS"}, "14/20"},
		{"location fallback", ChallengeItem{LocationId: "LOCATION_PARENT_PARIS"}, "14/20"},
		{"global", ChallengeItem{Type: "global", ParentLocationId: "LOCATION_PARENT_PARIS"}, "N/A"},
		{"missing profile entry", ChallengeItem{ParentLocationId: "LOCATION_PARENT_NEWZEALAND"}, "Unknown"},
		{"missing definition", ChallengeItem{ParentLocationId: "LOCATION_PARENT_UNKNOWN"}, "Unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatMasteryProgress(tc.challenge, profile.Extensions.Progression, masteries); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
