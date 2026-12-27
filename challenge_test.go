package main

import (
	"reflect"
	"testing"
)

func TestLoadChallenges(t *testing.T) {
	home := t.TempDir()
	const paris = `{"meta":{"Location":"LOCATION_PARENT_PARIS"},"groups":[{"CategoryId":"assassination","Challenges":[{
		"Id":"paris","Name":"NAME","Description":"DESC","Type":"contract","LocationId":"LOCATION_PARIS",
		"ParentLocationId":"LOCATION_PARENT_PARIS","Rewards":{"MasteryXP":4000},"InclusionData":{"ContractIds":["mission"]}
	}]}]}`
	const sapienza = `{"meta":{"Location":"LOCATION_PARENT_COASTALTOWN"},"groups":[{"CategoryId":"feats","Challenges":[{"Id":"sapienza"}]}]}`
	const global = `{"meta":{"Location":"Global"},"groups":[{"CategoryId":"classics","Challenges":[{"Id":"classic","Type":"global"}]}]}`
	const ignored = `{"groups":[{"Challenges":[{"Id":"must-not-load"}]}]}`
	for path, contents := range map[string]string{
		"PARIS/_PARIS_CHALLENGES.json":          paris,
		"SAPIENZA/_SAPIENZA_CHALLENGES.json":    sapienza,
		"_CLASSIC_CHALLENGES.json":              global,
		"PARIS/_H2_PARIS_CHALLENGES.json":       ignored,
		"PARIS/_LEGACY_PARIS_CHALLENGES.json":   ignored,
		"PARIS/THESHOWSTOPPER.json":             ignored,
		"BROKEN/_BROKEN_CHALLENGES.json":        `{`,
		"EMPTY/_EMPTY_CHALLENGES.json":          `{"groups":[]}`,
		"SNUG/_SNUG_CHALLENGES.json":            ignored,
		"ARCADE/_ARCADE_CHALLENGES.json":        ignored,
		"FEATURED/_FEATURED_CHALLENGES.json":    ignored,
		"SNIPER/NESTED/_NESTED_CHALLENGES.json": ignored,
	} {
		writeFixture(t, home, "peacock/contractdata/"+path, contents)
	}
	got := loadChallenges(home)
	want := map[string]ChallengeItem{
		"paris": {
			Id: "paris", Name: "NAME", Description: "DESC", Type: "contract", Category: "assassination",
			Location: "Paris", LocationId: "LOCATION_PARIS", ParentLocationId: "LOCATION_PARENT_PARIS",
			DestinationId: "LOCATION_PARENT_PARIS", Rewards: Rewards{MasteryXP: 4000},
			InclusionData: InclusionData{ContractIds: []string{"mission"}},
		},
		"sapienza": {Id: "sapienza", Category: "feats", Location: "Sapienza", DestinationId: "LOCATION_PARENT_COASTALTOWN"},
		"classic":  {Id: "classic", Type: "global", Category: "classics", Location: "Global", DestinationId: "Global"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loaded challenges:\n%#v\nwant:\n%#v", got, want)
	}
}

func TestChallengeForMission(t *testing.T) {
	mission := MissionMetadata{Id: "mission", Location: "location"}
	for _, tc := range []struct {
		name      string
		challenge ChallengeItem
		want      bool
	}{
		{"included contract", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"other", "mission"}}}, true},
		{"other contract", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"other"}}}, false},
		{"matching location", ChallengeItem{Type: "location", LocationId: "location"}, true},
		{"other location", ChallengeItem{Type: "location", LocationId: "elsewhere"}, false},
		{"matching parent", ChallengeItem{Type: "parentlocation", LocationId: "location"}, true},
		{"global with contract", ChallengeItem{Type: "global", InclusionData: InclusionData{ContractIds: []string{"mission"}}}, false},
		{"unknown", ChallengeItem{Type: "unknown"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isChallengeForMission(tc.challenge, mission); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
