package main

import (
	"reflect"
	"testing"
)

func TestLoadMissions(t *testing.T) {
	useLocalization(t, map[string]string{"TITLE": "The Showstopper"})
	home := t.TempDir()
	for path, contents := range map[string]string{
		"PARIS/PARIS.json":    `{"Metadata":{"Id":"paris","Title":"TITLE","Location":"LOCATION_PARIS","Type":"mission"}}`,
		"PARIS/MISMATCH.json": `{"Metadata":{"Title":"TITLE","Type":"mission"}}`,
		"ZZZ/DUPLICATE2.json": `{"Metadata":{"Id":"paris","Title":"TITLE","Type":"mission"}}`,
		"ZZZ/DUPLICATE.json":  `{"Metadata":{"Id":"paris","Title":"TITLE","Type":"mission"}}`,
		"PARIS/BROKEN.json":   `{`,
	} {
		writeFixture(t, home, "peacock/contractdata/"+path, contents)
	}
	got := loadMissions(home)
	want := MissionMetadata{Id: "paris", Title: "The Showstopper", Location: "LOCATION_PARIS", Type: "mission"}
	if len(got) != 1 || !reflect.DeepEqual(got["paris"], want) {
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
		{"contract", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"missing", "paris"}}}, "missing; The Showstopper"},
		{"location", ChallengeItem{Type: "location", LocationId: "LOCATION_PARIS"}, "Destination-wide"},
		{"global", ChallengeItem{Type: "global"}, "Global"},
		{"missing contract", ChallengeItem{Type: "contract"}, "Unknown"},
		{"missing location", ChallengeItem{Type: "location", LocationId: "missing"}, "Destination-wide"},
		{"unknown type", ChallengeItem{}, "Unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveMissionName(tc.challenge, missions); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
