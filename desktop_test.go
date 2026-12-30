package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func desktopFixture(t *testing.T) *DesktopApp {
	t.Helper()
	catalog, profile := queryFixture(t)
	root := t.TempDir()
	history, err := openHistoryStore(filepath.Join(root, "history.json"), "player")
	if err != nil {
		t.Fatal(err)
	}
	app := &DesktopApp{home: root, configDir: root, profilePath: filepath.Join(root, "player.json"), catalog: catalog, profile: profile, history: history, initialized: true, revision: 1}
	writeDesktopProfile(t, app.profilePath, profile)
	return app
}

func writeDesktopProfile(t *testing.T, path string, profile PlayerProfile) {
	t.Helper()
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestDesktopInitialConnectionDoesNotBackfill(t *testing.T) {
	home, config := t.TempDir(), t.TempDir()
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	writeFixture(t, config, "ica-archives/localization.json", `{"data":[{"hash":1,"text":"Fixture"}]}`)
	writeFixture(t, home, "peacock/static/LocationsData.json", `{}`)
	writeFixture(t, home, "peacock/contractdata/PARIS/_PARIS_CHALLENGES.json", challengePackage("LOCATION_PARENT_PARIS", "a", "location", "h3"))
	path := writeFixture(t, home, "peacock/userdata/users/player.json", `{"Extensions":{"ChallengeProgression":{"a":{"Completed":true}}}}`)
	app := &DesktopApp{home: home, configDir: config}
	snapshot, err := app.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Totals.Completed != 1 || snapshot.Revision != 1 || snapshot.HistoryCount != 0 || snapshot.ProfileID != "player" {
		t.Fatalf("wrong initial snapshot: %#v", snapshot)
	}
	if _, err := os.Stat(completionHistoryPath(config, path, false)); !os.IsNotExist(err) {
		t.Fatalf("startup wrote history: %v", err)
	}
}

func TestDesktopTestProfileAndHistoryIsolation(t *testing.T) {
	home, config := t.TempDir(), t.TempDir()
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	writeFixture(t, config, "ica-archives/localization.json", `{"data":[{"hash":1,"text":"Fixture"}]}`)
	writeFixture(t, home, "peacock/static/LocationsData.json", `{}`)
	writeFixture(t, home, "peacock/contractdata/PARIS/_PARIS_CHALLENGES.json", challengePackage("LOCATION_PARENT_PARIS", "a", "location", "h3"))
	const player = "c291cd1f-35a2-4d6e-8ab3-4ce4852724a3.json"
	normalPath := writeFixture(t, home, "peacock/userdata/users/"+player, `{"Extensions":{"ChallengeProgression":{"a":{"Completed":true}}}}`)
	testPath := writeFixture(t, home, "peacock-test/userdata/users/"+player, `{"Extensions":{"ChallengeProgression":{"a":{"Completed":false}}}}`)
	app := &DesktopApp{home: home, configDir: config, testMode: true}
	initial, err := app.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if !initial.TestMode || initial.Totals.Completed != 0 || initial.Totals.Total != 1 || app.profilePath != testPath {
		t.Fatalf("test mode loaded the wrong data: %#v", initial)
	}
	after, err := loadPlayerProfile(testPath)
	if err != nil {
		t.Fatal(err)
	}
	after.Extensions.ChallengeProgression["a"] = ObjectiveStatus{Completed: true}
	writeDesktopProfile(t, testPath, after)
	if snapshot, err := app.Refresh(); err != nil || snapshot.HistoryCount != 1 {
		t.Fatalf("missing test completion: %#v %v", snapshot, err)
	}
	if _, err := openHistoryStore(completionHistoryPath(config, testPath, true), profileID(testPath)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(completionHistoryPath(config, normalPath, false)); !os.IsNotExist(err) {
		t.Fatalf("test mode touched normal history: %v", err)
	}
	if err := os.Remove(testPath); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Refresh(); err == nil {
		t.Fatal("missing test profile silently fell back to the normal profile")
	}
}

func TestDesktopRefreshTracksCompletionsAndKeepsLastGoodProfile(t *testing.T) {
	app := desktopFixture(t)
	initial, err := app.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	after, err := loadPlayerProfile(app.profilePath)
	if err != nil {
		t.Fatal(err)
	}
	after.Extensions.ChallengeProgression["mission"] = ObjectiveStatus{Completed: true}
	writeDesktopProfile(t, app.profilePath, after)
	next, err := app.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if next.Revision != initial.Revision+1 || next.Totals.Completed != initial.Totals.Completed+1 || next.HistoryCount != 1 || next.Recent[0].ChallengeID != "mission" {
		t.Fatalf("missing completion: %#v", next)
	}
	repeat, err := app.Refresh()
	if err != nil || repeat.Revision != next.Revision || repeat.HistoryCount != 1 {
		t.Fatalf("duplicate completion: %#v %v", repeat, err)
	}
	if err := os.WriteFile(app.profilePath, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Refresh(); err == nil {
		t.Fatal("accepted incomplete JSON")
	}
	report, err := app.GetChallenges(ChallengeFilters{MissionID: "story"}, "completed")
	if err != nil || len(report.Challenges) != 2 {
		t.Fatalf("lost last valid profile: %#v %v", report, err)
	}
	writeDesktopProfile(t, app.profilePath, after)
	if recovered, err := app.Refresh(); err != nil || recovered.HistoryCount != 1 {
		t.Fatalf("failed recovery: %#v %v", recovered, err)
	}
}

func TestDesktopHistoryWriteFailureRetriesWithoutDuplicate(t *testing.T) {
	app := desktopFixture(t)
	path := app.history.path
	blocker := writeFixture(t, t.TempDir(), "blocker", "file")
	app.history.path = filepath.Join(blocker, "history.json")
	after, err := loadPlayerProfile(app.profilePath)
	if err != nil {
		t.Fatal(err)
	}
	after.Extensions.ChallengeProgression["mission"] = ObjectiveStatus{Completed: true}
	writeDesktopProfile(t, app.profilePath, after)
	snapshot, err := app.Refresh()
	if err != nil || snapshot.Warning == "" || snapshot.HistoryCount != 1 {
		t.Fatalf("failed save lost event: %#v %v", snapshot, err)
	}
	app.history.path = path
	recovered, err := app.Refresh()
	if err != nil || recovered.Warning != "" || recovered.HistoryCount != 1 || recovered.Revision != snapshot.Revision {
		t.Fatalf("incorrect retry: %#v %v", recovered, err)
	}
	reopened, err := openHistoryStore(path, "player")
	if err != nil || len(reopened.history.Completions) != 1 {
		t.Fatalf("history not persisted: %v", err)
	}
}

func TestDesktopChallengeViewsAndGlobalScope(t *testing.T) {
	app := desktopFixture(t)
	filters := ChallengeFilters{DestinationID: "parent-paris", MissionID: "story"}
	for status, count := range map[string]int{"outstanding": 3, "completed": 1, "all": 4} {
		report, err := app.GetChallenges(filters, status)
		if err != nil || len(report.Challenges) != count || report.Totals.Total != 4 || report.Totals.Completed != 1 {
			t.Fatalf("%s: %#v %v", status, report, err)
		}
	}
	global, err := app.GetChallenges(ChallengeFilters{GlobalOnly: true}, "all")
	if err != nil || len(global.Challenges) != 1 || global.Challenges[0].Destination != "Global" {
		t.Fatalf("wrong global scope: %#v %v", global, err)
	}
	if _, err := app.GetChallenges(filters, "invalid"); err == nil {
		t.Fatal("accepted invalid status")
	}
	if _, err := (&DesktopApp{}).GetHistory(""); err == nil {
		t.Fatal("queried disconnected history")
	}
	snapshot, err := app.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Missions) == 0 || len(snapshot.Destinations) == 0 || strings.Contains(snapshot.Missions[0].Name, "Creation template") {
		t.Fatalf("missing desktop navigation data: %#v", snapshot)
	}
}

func TestDesktopConcurrentQueriesAndRefresh(t *testing.T) {
	app := desktopFixture(t)
	var group sync.WaitGroup
	for i := 0; i < 6; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, err := app.Refresh(); err != nil {
				t.Error(err)
			}
			if _, err := app.GetChallenges(ChallengeFilters{}, "all"); err != nil {
				t.Error(err)
			}
			if _, err := app.GetHistory(""); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
}

func TestDesktopLocalizationPickerPersistsOnlyValidExports(t *testing.T) {
	config, files := t.TempDir(), t.TempDir()
	valid := writeFixture(t, files, "export.json", `{"data":[{"hash":1,"text":"Fixture"}]}`)
	invalid := writeFixture(t, files, "invalid.json", `{}`)
	app := &DesktopApp{configDir: config, chooseLocalization: func() (string, error) { return "", nil }}
	if selected, err := app.ChooseLocalization(); err != nil || selected {
		t.Fatalf("cancellation: %v %v", selected, err)
	}
	app.chooseLocalization = func() (string, error) { return invalid, nil }
	if _, err := app.ChooseLocalization(); err == nil {
		t.Fatal("accepted invalid localization")
	}
	if _, err := os.Stat(filepath.Join(config, "ica-archives", "desktop-settings.json")); !os.IsNotExist(err) {
		t.Fatal("cancelled/invalid picker changed settings")
	}
	app.chooseLocalization = func() (string, error) { return valid, nil }
	if selected, err := app.ChooseLocalization(); err != nil || !selected {
		t.Fatalf("valid selection: %v %v", selected, err)
	}
	if path, err := desktopLocalizationPath(config); err != nil || path != valid {
		t.Fatalf("saved location not restored: %s %v", path, err)
	}
}
