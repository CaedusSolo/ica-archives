package main

import (
	"encoding/json/v2"
	"reflect"
	"testing"
)

func testLocations() LocationIndex {
	locations := LocationIndex{Children: make(map[string]LocationDefinition)}
	for child, parent := range map[string]string{"paris": "parent-paris", "paris-special": "parent-paris", "sapienza": "parent-sapienza"} {
		definition := LocationDefinition{Id: child}
		definition.Properties.ParentLocation = parent
		definition.Properties.ExcludeParentChallenges = child == "paris-special"
		locations.Children[child] = definition
	}
	return locations
}

func TestChallengeApplicability(t *testing.T) {
	locations := testLocations()
	mission := MissionMetadata{Id: "mission", Type: "mission", Location: "paris"}
	featured := MissionMetadata{Id: "featured", Type: "featured", Location: "paris"}
	elusive := MissionMetadata{Id: "elusive", Type: "elusive", Location: "paris"}
	arcade := MissionMetadata{Id: "level", Type: "arcade", Location: "paris", InGroup: "series"}
	contracts := map[string]MissionMetadata{"series": {Id: "series", Type: "arcade", Location: "sapienza"}}
	for _, tc := range []struct {
		name      string
		challenge ChallengeItem
		contract  MissionMetadata
		want      bool
	}{
		{"parent destination", ChallengeItem{Type: "parentlocation", LocationId: "parent-paris", ParentLocationId: "parent-paris"}, mission, true},
		{"unrelated destination", ChallengeItem{Type: "parentlocation", LocationId: "parent-sapienza", ParentLocationId: "parent-sapienza"}, mission, false},
		{"excluded parent", ChallengeItem{Type: "parentlocation", LocationId: "parent-paris", ParentLocationId: "parent-paris"}, MissionMetadata{Id: "special", Type: "flashback", Location: "paris-special"}, false},
		{"shared location in contracts", ChallengeItem{Type: "location", LocationId: "paris", ParentLocationId: "parent-paris"}, featured, true},
		{"featured milestone", ChallengeItem{Type: "global", InclusionData: InclusionData{ContractTypes: []string{"featured"}}}, featured, true},
		{"ordinary contract not featured", ChallengeItem{Type: "global", InclusionData: InclusionData{ContractTypes: []string{"featured"}}}, MissionMetadata{Id: "custom", Type: "usercreated", Location: "paris"}, false},
		{"global conjunctive restrictions", ChallengeItem{Type: "global", InclusionData: InclusionData{ContractTypes: []string{"featured"}, Locations: []string{"sapienza"}}}, featured, false},
		{"elusive location challenge", ChallengeItem{Type: "location", LocationId: "paris", ParentLocationId: "parent-paris", Tags: []string{"elusive"}}, elusive, true},
		{"elusive excluded from arcade", ChallengeItem{Type: "location", LocationId: "paris", ParentLocationId: "parent-paris", Tags: []string{"elusive"}}, arcade, false},
		{"arcade group reference", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"series"}}}, arcade, true},
		{"arcade level reference", ChallengeItem{Type: "contract", InclusionData: InclusionData{ContractIds: []string{"level"}}}, arcade, true},
		{"creation excluded", ChallengeItem{Type: "location", LocationId: "paris"}, MissionMetadata{Id: "creation", Type: "creation", Location: "paris"}, false},
		{"pack membership", ChallengeItem{Type: "global", Tags: []string{"example-pack"}, PackageLocations: []string{"parent-paris"}, InclusionData: InclusionData{ContractIds: []string{"other"}}}, mission, true},
		{"pack unrelated destination", ChallengeItem{Type: "global", Tags: []string{"example-pack"}, PackageLocations: []string{"parent-sapienza"}, InclusionData: InclusionData{ContractIds: []string{"other"}}}, mission, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ChallengeAppliesToContract(tc.challenge, tc.contract, locations, contracts); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGlobalInclusionNullAndEmpty(t *testing.T) {
	contract := MissionMetadata{Id: "a", Type: "sniper", Gamemodes: []string{"sniper"}}
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{`null`, true}, {`{}`, false}, {`{"ContractIds":[]}`, false},
		{`{"ContractIds":null,"ContractTypes":["sniper"]}`, true},
		{`{"ContractTypes":["sniper"],"GameModes":["sniper"]}`, true},
		{`{"ContractTypes":["sniper"],"GameModes":["other"]}`, false},
	} {
		var data InclusionData
		if err := json.Unmarshal([]byte(tc.input), &data); err != nil {
			t.Fatal(err)
		}
		if got := matchesInclusion(data, contract); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestChallengeModesSharedAndFlashback(t *testing.T) {
	contracts := map[string]MissionMetadata{
		"story":      {Id: "story", Type: "mission", Location: "paris"},
		"featured":   {Id: "featured", Type: "featured", Location: "paris"},
		"custom":     {Id: "custom", Type: "usercreated", Location: "paris"},
		"assignment": {Id: "assignment", Type: "flashback", Location: "paris-special"},
	}
	shared := ChallengeItem{Type: "location", LocationId: "paris", ParentLocationId: "parent-paris"}
	if got := challengeModes(shared, contracts, testLocations()); !reflect.DeepEqual(got, []string{modeContracts, modeStory}) {
		t.Fatalf("shared modes: %v", got)
	}
	assignment := ChallengeItem{Type: "contract", SourcePath: "ELUSIVE/ASSIGNMENT.json", InclusionData: InclusionData{ContractIds: []string{"assignment"}}}
	if got := challengeModes(assignment, contracts, testLocations()); !reflect.DeepEqual(got, []string{"Special Assignment"}) {
		t.Fatalf("folder determined mode: %v", got)
	}
}
