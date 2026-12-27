package main

import (
	"slices"
	"testing"
)

func TestNewlyCompletedChallenges(t *testing.T) {
	before := Objectives{
		"already": {Completed: true}, "newly": {}, "pending": {}, "removed": {Completed: true},
	}
	after := Objectives{
		"already": {Completed: true}, "newly": {Completed: true}, "unseen": {Completed: true},
		"pending": {CurrentState: "InProgress", Ticked: true},
	}
	got := newlyCompletedChallenges(before, after)
	slices.Sort(got) // Map iteration order is intentionally unspecified.
	if !slices.Equal(got, []string{"newly", "unseen"}) {
		t.Fatalf("unexpected completion diff: %v", got)
	}
	if before["newly"].Completed || len(before) != 4 {
		t.Fatal("diff mutated the previous profile")
	}
	for _, pair := range [][2]Objectives{{after, after}, {before, nil}, {nil, nil}} {
		if got := newlyCompletedChallenges(pair[0], pair[1]); len(got) != 0 {
			t.Errorf("expected no completions, got %v", got)
		}
	}
	if got := newlyCompletedChallenges(nil, Objectives{"first": {Completed: true}}); !slices.Equal(got, []string{"first"}) {
		t.Errorf("new profile: got %v", got)
	}
}

func TestDestinationProgress(t *testing.T) {
	challenges := map[string]ChallengeItem{
		"done": {Location: "Paris"}, "pending": {Location: "Paris"}, "unseen": {Location: "Paris"},
		"elsewhere": {Location: "Sapienza"}, "global": {Location: "Global", Type: "global"},
	}
	progression := Objectives{"done": {Completed: true}, "elsewhere": {Completed: true}, "unknown": {Completed: true}}
	for _, tc := range []struct {
		location         string
		completed, total int
	}{
		{"Paris", 1, 3}, {"Sapienza", 1, 1}, {"Global", 0, 1}, {"Missing", 0, 0},
	} {
		completed, total := getDestinationProgress(tc.location, challenges, progression)
		if completed != tc.completed || total != tc.total {
			t.Errorf("%s: got %d/%d, want %d/%d", tc.location, completed, total, tc.completed, tc.total)
		}
	}
	if completed, total := getDestinationProgress("Paris", challenges, nil); completed != 0 || total != 3 {
		t.Errorf("empty profile: got %d/%d, want 0/3", completed, total)
	}
}

func TestMissionProgress(t *testing.T) {
	mission := MissionMetadata{Id: "mission", Location: "paris"}
	challenges := map[string]ChallengeItem{
		"done":              {Location: "Paris", Type: "contract", InclusionData: InclusionData{ContractIds: []string{"mission"}}},
		"pending":           {Location: "Paris", Type: "location", LocationId: "paris"},
		"other mission":     {Location: "Paris", Type: "contract", InclusionData: InclusionData{ContractIds: []string{"other"}}},
		"other destination": {Location: "Sapienza", Type: "location", LocationId: "sapienza"},
		"global":            {Location: "Paris", Type: "global"},
	}
	completed, total := getMissionProgress(mission, "Paris", challenges, Objectives{
		"done": {Completed: true}, "other mission": {Completed: true}, "global": {Completed: true},
	})
	if completed != 1 || total != 2 {
		t.Fatalf("got %d/%d, want 1/2", completed, total)
	}
}
