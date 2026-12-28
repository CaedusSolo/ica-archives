package main

import (
	"bytes"
	"log"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCatalogLoadsModesAndSniperTracks(t *testing.T) {
	useLocalization(t, map[string]string{"AUSTRIA": "Himmelstein"})
	home := t.TempDir()
	writeFixture(t, home, "peacock/static/LocationsData.json", `{"parents":{"parent-sniper":{"DisplayNameLocKey":"AUSTRIA"}},"children":{"sniper-location":{"Properties":{"ParentLocation":"parent-sniper"}}}}`)
	for name, contents := range map[string]string{
		"SNIPER/SNIPER.json":                   `{"Metadata":{"Id":"sniper","Title":"Sniper mission","Type":"sniper","Location":"sniper-location","CharacterSetup":[{"Characters":[{"Name":"47","MandatoryLoadout":["rifle"]}]}]}}`,
		"PARIS/ELUSIVE/ELUSIVE.json":           `{"Metadata":{"Id":"elusive","Title":"Target","Type":"elusive"}}`,
		"PARIS/ELUSIVE/ASSIGNMENT.json":        `{"Metadata":{"Id":"assignment","Title":"Assignment","Type":"flashback"}}`,
		"ARCADE/SERIES/SERIES.json":            `{"Metadata":{"Id":"series","Title":"Series","Type":"arcade","GroupDefinition":{"Type":"arcade","Order":["level"]}}}`,
		"ARCADE/SERIES/LEVEL.json":             `{"Metadata":{"Id":"level","Title":"Level","Type":"arcade","InGroup":"series"}}`,
		"FEATURED/FEATURED.json":               `{"Metadata":{"Id":"featured","Title":"Featured","Type":"featured"}}`,
		"SNIPER/_AUSTRIA_MASTERY.json":         `{"LocationId":"parent-sniper","GameVersions":["h2","h3"],"SubPackages":[{"Id":"rifle","MaxLevel":15}]}`,
		"SNIPER/_AUSTRIA_CHALLENGES.json":      `{"meta":{"Location":"parent-sniper","GameVersions":["h3"]},"groups":[{"CategoryId":"feats","Challenges":[{"Id":"sniper-challenge","Type":"contract","ParentLocationId":"parent-sniper","InclusionData":{"ContractIds":["sniper"]}}]}]}`,
		"PARIS/_PARIS_ELUSIVE_CHALLENGES.json": `{"meta":{"Location":"paris","GameVersions":["h1","h2","h3"]},"groups":[{"CategoryId":"elusive","Challenges":[{"Id":"et","Type":"contract","Tags":["elusive"],"InclusionData":{"ContractIds":["elusive"]}}]}]}`,
		"ARCADE/_ARCADE_CHALLENGES.json":       `{"meta":{"Location":"GLOBAL_ARCADE_CHALLENGES","GameVersions":["h3"]},"groups":[{"CategoryId":"arcade","Challenges":[{"Id":"arcade","Type":"contract","InclusionData":{"ContractIds":["series"]}}]}]}`,
		"FEATURED/_FEATURED_CHALLENGES.json":   `{"meta":{"Location":"GLOBAL_FEATURED_CHALLENGES","GameVersions":["h3"]},"groups":[{"CategoryId":"featured_hm3","Challenges":[{"Id":"milestone","Type":"global","InclusionData":{"ContractTypes":["featured"]}}]}]}`,
		"GLOBAL/_OLD_CHALLENGES.json":          challengePackage("Global", "old", "global", "h2"),
		"GLOBAL/_UNTAGGED_CHALLENGES.json":     `{"meta":{"Location":"Global"},"groups":[{"Challenges":[{"Id":"untagged","Type":"global"}]}]}`,
	} {
		writeFixture(t, home, "peacock/contractdata/"+name, contents)
	}
	writeFixture(t, home, "peacock/contracts/custom.ocre", `{"Metadata":{"Id":"custom","Title":"Custom","Type":"usercreated"}}`)
	catalog := loadCatalog(home)
	if len(catalog.Challenges) != 4 {
		t.Fatalf("wrong version filtering: %#v", catalog.Challenges)
	}
	for id, mode := range map[string]string{"sniper-challenge": modeSniper, "et": modeElusive, "arcade": modeArcade, "milestone": modeContracts} {
		if got := catalog.Challenges[id].Modes; !reflect.DeepEqual(got, []string{mode}) {
			t.Errorf("%s: %v", id, got)
		}
	}
	if catalog.Contracts["custom"].Type != "usercreated" || catalog.Contracts["assignment"].Type != "flashback" {
		t.Fatal("missing contract types")
	}
	if catalog.Challenges["sniper-challenge"].Location != "Himmelstein" {
		t.Fatal("location was not resolved")
	}
	path := writeFixture(t, home, "profile.json", `{"Extensions":{"ChallengeProgression":{},"progression":{"Locations":{"parent-sniper":{"rifle":{"Level":7,"Xp":1234}}}}}}`)
	profile, err := loadPlayerProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := formatMasteryProgress(catalog.Challenges["sniper-challenge"], profile.Extensions.Progression, catalog.Masteries); got != "47: 7/15" {
		t.Fatalf("wrong rifle mastery: %s", got)
	}
}

func TestSharedPackagesMergeAndConflictsAreReported(t *testing.T) {
	home := t.TempDir()
	for _, location := range []string{"A", "B"} {
		writeFixture(t, home, "peacock/contractdata/"+location+"/_"+location+"_CHALLENGES.json", challengePackage(location, "shared", "global", "h3"))
	}
	conflict := strings.Replace(challengePackage("C", "shared", "global", "h3"), `"Type":"global"`, `"Type":"global","Name":"Conflicting name"`, 1)
	writeFixture(t, home, "peacock/contractdata/C/_C_CHALLENGES.json", conflict)
	var diagnostics bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&diagnostics)
	t.Cleanup(func() { log.SetOutput(previous) })
	challenges := loadChallenges(home)
	if len(challenges) != 1 || !slices.Equal(challenges["shared"].PackageLocations, []string{"A", "B"}) {
		t.Fatalf("duplicate membership lost: %#v", challenges)
	}
	if strings.Count(diagnostics.String(), "Conflicting challenge") != 1 {
		t.Fatalf("unexpected diagnostics: %s", diagnostics.String())
	}
}
