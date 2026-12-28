package main

import (
	"reflect"
	"testing"
)

func TestLoadChallenges(t *testing.T) {
	home := t.TempDir()
	for name, contents := range map[string]string{
		"PARIS/_PARIS_CHALLENGES.json":         `{"meta":{"Location":"LOCATION_PARENT_PARIS","GameVersions":["h3"]},"groups":[{"CategoryId":"assassination","Challenges":[{"Id":"paris","Name":"NAME","Description":"DESC","Type":"contract","LocationId":"LOCATION_PARIS","ParentLocationId":"LOCATION_PARENT_PARIS","Rewards":{"MasteryXP":4000},"InclusionData":{"ContractIds":["mission"]}}]}]}`,
		"SAPIENZA/_SAPIENZA_CHALLENGES.json":   challengePackage("LOCATION_PARENT_COASTALTOWN", "sapienza", "location", "h3"),
		"GLOBAL/_CLASSICS_CHALLENGES.json":     challengePackage("GLOBAL_CLASSIC_CHALLENGES", "classic", "global", "h3"),
		"PARIS/_H2_PARIS_CHALLENGES.json":      challengePackage("LOCATION_PARENT_PARIS", "old", "contract", "h2"),
		"SNIPER/_AUSTRIA_CHALLENGES.json":      challengePackage("LOCATION_PARENT_AUSTRIA", "sniper", "contract", "h3"),
		"FEATURED/_FEATURED_CHALLENGES.json":   challengePackage("GLOBAL_FEATURED_CHALLENGES", "featured", "global", "h3"),
		"ARCADE/_ARCADE_CHALLENGES.json":       challengePackage("GLOBAL_ARCADE_CHALLENGES", "arcade", "global", "h3"),
		"PARIS/_PARIS_ELUSIVE_CHALLENGES.json": challengePackage("LOCATION_PARENT_PARIS", "elusive", "contract", "h3"),
		"BROKEN/_BROKEN_CHALLENGES.json":       `{`,
		"EMPTY/_EMPTY_CHALLENGES.json":         `{"groups":[]}`,
	} {
		writeFixture(t, home, "peacock/contractdata/"+name, contents)
	}
	got := loadChallenges(home)
	if len(got) != 7 {
		t.Fatalf("got %d challenges, want 7: %#v", len(got), got)
	}
	paris := got["paris"]
	if paris.Location != "Paris" || paris.Category != "assassination" || paris.Rewards.MasteryXP != 4000 || paris.Name != "NAME" || paris.Description != "DESC" ||
		!reflect.DeepEqual(paris.InclusionData.ContractIds, []string{"mission"}) || paris.SourcePath == "" {
		t.Fatalf("lost challenge fields: %#v", paris)
	}
	if got["classic"].Location != "Global" || got["classic"].PackageLocation != "GLOBAL_CLASSIC_CHALLENGES" || got["classic"].DestinationId != "" {
		t.Fatal("global grouping was treated as a destination")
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
