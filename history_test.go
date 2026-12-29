package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func historyTestTime() time.Time {
	return time.Date(2026, 12, 29, 12, 30, 0, 123, time.UTC)
}

func TestDetectChallengeCompletions(t *testing.T) {
	before := Objectives{"old": {Completed: true}, "b": {}, "pending": {}}
	after := Objectives{"old": {Completed: true}, "b": {Completed: true}, "a": {Completed: true}, "pending": {Ticked: true, CurrentState: "Success"}}
	at := historyTestTime().In(time.FixedZone("local", 8*60*60))
	want := []ChallengeCompletion{{"a", at.UTC()}, {"b", at.UTC()}}
	if got := detectChallengeCompletions(before, after, at); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if before["b"].Completed || len(before) != 3 {
		t.Fatal("detection changed the baseline")
	}
	for _, snapshots := range [][2]Objectives{{after, after}, {after, before}, {nil, nil}} {
		if got := detectChallengeCompletions(snapshots[0], snapshots[1], at); len(got) != 0 {
			t.Fatalf("unexpected completions: %#v", got)
		}
	}
}

func TestHistoryPersistsFirstObservationAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history", "player.json")
	store, err := openHistoryStore(path, "player")
	if err != nil {
		t.Fatal(err)
	}
	baseline := Objectives{"old": {Completed: true}, "a": {}, "b": {}}
	// Startup and unchanged polls must not backfill already-completed challenges.
	if err := store.Record(detectChallengeCompletions(baseline, baseline, historyTestTime())); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("empty history unexpectedly written: %v", err)
	}
	after := Objectives{"old": {Completed: true}, "a": {Completed: true}, "b": {Completed: true}}
	events := detectChallengeCompletions(baseline, after, historyTestTime())
	if err := store.Record(events); err != nil {
		t.Fatal(err)
	}
	if err := store.Record(events); err != nil {
		t.Fatal(err)
	}
	reopened, err := openHistoryStore(path, "player")
	if err != nil {
		t.Fatal(err)
	}
	// A reset and recompletion must not replace the first observation time.
	if err := reopened.Record([]ChallengeCompletion{{"a", historyTestTime().Add(time.Hour)}, {"c", historyTestTime().Add(time.Hour)}}); err != nil {
		t.Fatal(err)
	}
	reopened, err = openHistoryStore(path, "player")
	if err != nil {
		t.Fatal(err)
	}
	entries := reopened.Query(Catalog{}, "")
	if len(entries) != 3 || entries[0].ChallengeID != "c" || entries[1].ChallengeID != "a" || entries[2].ChallengeID != "b" {
		t.Fatalf("wrong deduplication/order: %#v", entries)
	}
	if !entries[1].ObservedAt.Equal(historyTestTime()) {
		t.Fatal("first observation time changed")
	}
}

func TestHistoryRetriesFailedSaveWithoutLosingRecords(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "player.json")
	store, err := openHistoryStore(path, "player")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Record([]ChallengeCompletion{{"a", historyTestTime()}}); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A file used as the parent directory produces a deterministic write failure.
	blocker := writeFixture(t, root, "blocker", "not a directory")
	store.path = filepath.Join(blocker, "player.json")
	events := []ChallengeCompletion{{"b", historyTestTime().Add(time.Minute)}}
	if err := store.Record(events); err == nil {
		t.Fatal("expected save failure")
	}
	if !store.dirty || len(store.Query(Catalog{}, "")) != 2 {
		t.Fatal("pending completion was lost")
	}
	unchanged, err := os.ReadFile(path)
	if err != nil || string(unchanged) != string(original) {
		t.Fatalf("previous history changed: %v", err)
	}
	store.path = path
	if err := store.Record(nil); err != nil {
		t.Fatal(err)
	}
	if store.dirty {
		t.Fatal("successful retry left history dirty")
	}
	reopened, err := openHistoryStore(path, "player")
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Query(Catalog{}, ""); len(got) != 2 || !got[0].ObservedAt.Equal(events[0].ObservedAt) {
		t.Fatalf("retry changed or lost pending record: %#v", got)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, ".history-*.tmp"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary files left behind: %v %v", leftovers, err)
	}
}

func TestHistoryFailedReplacementCleansTemporaryFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "history.json")
	marker := writeFixture(t, path, "keep", "existing data")
	err := writeCompletionHistory(path, CompletionHistory{Version: 1, PlayerID: "player"})
	if err == nil {
		t.Fatal("expected error replacing a directory")
	}
	if content, err := os.ReadFile(marker); err != nil || string(content) != "existing data" {
		t.Fatalf("existing data damaged: %v", err)
	}
	leftovers, err := filepath.Glob(filepath.Join(root, ".history-*.tmp"))
	if err != nil || len(leftovers) != 0 {
		t.Fatalf("temporary files left behind: %v %v", leftovers, err)
	}
}

func TestHistoryRejectsInvalidFilesWithoutOverwriting(t *testing.T) {
	for name, contents := range map[string]string{
		"corrupt":         "{",
		"version":         `{"version":2,"playerId":"player","completions":[]}`,
		"missing version": `{"playerId":"player","completions":[]}`,
		"wrong player":    `{"version":1,"playerId":"other","completions":[]}`,
		"missing player":  `{"version":1,"completions":[]}`,
		"missing time":    `{"version":1,"playerId":"player","completions":[{"challengeId":"a"}]}`,
		"missing id":      `{"version":1,"playerId":"player","completions":[{"observedAt":"2026-12-29T00:00:00Z"}]}`,
		"duplicate":       `{"version":1,"playerId":"player","completions":[{"challengeId":"a","observedAt":"2026-12-29T00:00:00Z"},{"challengeId":"a","observedAt":"2026-12-30T00:00:00Z"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFixture(t, t.TempDir(), "history.json", contents)
			if _, err := openHistoryStore(path, "player"); err == nil {
				t.Fatal("invalid history accepted")
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != contents {
				t.Fatalf("invalid history overwritten: %v", err)
			}
		})
	}
}

func TestHistorySeparatesPlayersAndTestProfiles(t *testing.T) {
	root := t.TempDir()
	paths := []string{
		completionHistoryPath(root, "/peacock/userdata/users/alice.json", false),
		completionHistoryPath(root, "/peacock/userdata/users/bob.json", false),
		completionHistoryPath(root, "/peacock-test/userdata/users/alice.json", true),
	}
	for i, path := range paths {
		player := "alice"
		if i == 1 {
			player = "bob"
		}
		store, err := openHistoryStore(path, player)
		if err != nil {
			t.Fatal(err)
		}
		if len(store.Query(Catalog{}, "")) != 0 {
			t.Fatal("history leaked between players or test profiles")
		}
		if err := store.Record([]ChallengeCompletion{{"a", historyTestTime()}}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := openHistoryStore(paths[0], "bob"); err == nil {
		t.Fatal("opened another player's history")
	}
}

func TestHistoryQueryAndOutput(t *testing.T) {
	useLocalization(t, map[string]string{"NAME": "A challenge", "DESC": "<li>First</li>\n<li>Second</li>"})
	store, err := openHistoryStore(filepath.Join(t.TempDir(), "history.json"), "player")
	if err != nil {
		t.Fatal(err)
	}
	if output := captureOutput(t, func() { printCompletionHistory(store.Query(Catalog{}, "")) }); !strings.Contains(output, "No recorded challenge completions") {
		t.Fatalf("wrong empty state: %s", output)
	}
	if err := store.Record([]ChallengeCompletion{{"known", historyTestTime()}, {"unknown", historyTestTime()}, {"global", historyTestTime()}}); err != nil {
		t.Fatal(err)
	}
	catalog := Catalog{
		Challenges: map[string]ChallengeItem{
			"known":  {Id: "known", Name: "NAME", Description: "DESC", Type: "contract", Category: "feats", DestinationId: "paris", Location: "Paris", InclusionData: InclusionData{ContractIds: []string{"mission"}}, Modes: []string{modeStory}},
			"global": {Id: "global", Name: "RAW_NAME", Description: "RAW_DESCRIPTION", Type: "global"},
		},
		Contracts: map[string]MissionMetadata{"mission": {Title: "The Showstopper"}},
	}
	entries := store.Query(catalog, "paris")
	if len(entries) != 1 || entries[0].Name != "A challenge" || entries[0].Description != "First \nSecond" || entries[0].Mission != "The Showstopper" {
		t.Fatalf("wrong filtered/resolved history: %#v", entries)
	}
	entries[0].Modes[0] = "changed"
	if catalog.Challenges["known"].Modes[0] != modeStory {
		t.Fatal("query exposed mutable catalog slice")
	}
	if entries := store.Query(catalog, "sapienza"); len(entries) != 0 {
		t.Fatalf("wrong destination filter: %#v", entries)
	}
	output := captureOutput(t, func() { printCompletionHistory(store.Query(catalog, "")) })
	for _, want := range []string{"first observed; newest first", "2026-12-29T12:30:00.000000123Z", "Completed:   A challenge", "First \nSecond", "Applicable missions: The Showstopper", "Applicable modes:    Story", "Completed:   unknown", "metadata unavailable", "RAW_NAME", "RAW_DESCRIPTION", "Location:    Global"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in:\n%s", want, output)
		}
	}
	if strings.Contains(output, "Mastery:") || strings.Contains(output, "Progress:") {
		t.Fatal("history invented historical progression")
	}
	// Metadata is resolved at query time, rather than saved as stale display text.
	challenge := catalog.Challenges["known"]
	challenge.Name = "Renamed challenge"
	catalog.Challenges["known"] = challenge
	if got := store.Query(catalog, "paris")[0].Name; got != "Renamed challenge" {
		t.Fatalf("stale metadata: %s", got)
	}
}
