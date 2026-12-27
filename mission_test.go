package main

import "testing"

func TestLoadMissions(t *testing.T) {
	useLocalization(t, map[string]string{"TITLE": "The Showstopper"})
	previous := mission_file_lookup
	t.Cleanup(func() { mission_file_lookup = previous })
	mission_file_lookup = map[string]string{
		"paris": "PARIS", "mismatch": "MISMATCH", "missing": "MISSING", "duplicate": "DUPLICATE", "broken": "BROKEN",
	}
	home := t.TempDir()
	for path, contents := range map[string]string{
		"PARIS/PARIS.json":     `{"Metadata":{"Id":"paris","Title":"TITLE","Location":"LOCATION_PARIS","Type":"mission"}}`,
		"PARIS/MISMATCH.json":  `{"Metadata":{"Id":"wrong","Title":"TITLE"}}`,
		"PARIS/DUPLICATE.json": `{"Metadata":{"Id":"duplicate","Title":"TITLE"}}`,
		"OTHER/DUPLICATE.json": `{"Metadata":{"Id":"duplicate","Title":"TITLE"}}`,
		"PARIS/BROKEN.json":    `{`,
	} {
		writeFixture(t, home, "peacock/contractdata/"+path, contents)
	}
	got := loadMissions(home)
	want := MissionMetadata{Id: "paris", Title: "The Showstopper", Location: "LOCATION_PARIS", Type: "mission"}
	if len(got) != 1 || got["paris"] != want {
		t.Fatalf("got %#v, want only %#v", got, want)
	}
}

func TestResolveMissionName(t *testing.T) {
	missions := map[string]MissionMetadata{"paris": {Id: "paris", Title: "The Showstopper", Location: "LOCATION_PARIS"}}
	for _, tc := range []struct {
		name      string
		challenge ChallengeItem
		want      string
	}{
		{"contract", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"missing", "paris"}}}, "The Showstopper"},
		{"location", ChallengeItem{Type: "location", LocationId: "LOCATION_PARIS"}, "The Showstopper"},
		{"global", ChallengeItem{Type: "global"}, "Global"},
		{"missing contract", ChallengeItem{Type: "contract"}, "Unknown"},
		{"missing location", ChallengeItem{Type: "location", LocationId: "missing"}, "Unknown"},
		{"unknown type", ChallengeItem{}, "Unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveMissionName(tc.challenge, missions); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
