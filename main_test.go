package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
)

func captureOutput(t *testing.T, print func()) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "stdout.txt"))
	if err != nil {
		t.Fatal(err)
	}
	previousStdout, previousNoColor := os.Stdout, color.NoColor
	os.Stdout, color.NoColor = file, true
	defer func() {
		os.Stdout, color.NoColor = previousStdout, previousNoColor
		file.Close()
	}()
	print()
	contents, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestCompletedChallengeOutput(t *testing.T) {
	useLocalization(t, map[string]string{"NAME": "Completed challenge", "DESC": "<li>First objective</li><li>Second objective</li>"})
	challenge := ChallengeItem{
		Id: "done", Name: "NAME", Description: "DESC", Type: "contract", Category: "assassination",
		Location: "Paris", ParentLocationId: "LOCATION_PARENT_PARIS", Rewards: Rewards{MasteryXP: 4000},
		InclusionData: InclusionData{ContractIds: []string{"mission"}},
	}
	output := captureOutput(t, func() {
		printCompletedChallenge(challenge,
			map[string]ChallengeItem{"done": challenge, "pending": {Location: "Paris"}},
			map[string]MissionMetadata{"mission": {Title: "The Showstopper"}},
			Objectives{"done": {Completed: true}},
			PlayerProgression{Locations: map[string]LocationMastery{"LOCATION_PARENT_PARIS": {Level: 14}}},
			map[string]MasteryFile{"LOCATION_PARENT_PARIS": {MaxLevel: 20}},
		)
	})
	want := "Completed:   Completed challenge\n" +
		"Description: First objective; Second objective\n" +
		"Mission:     The Showstopper\n" +
		"Mode:        Unknown\n" +
		"Location:    Paris\n" +
		"Category:    assassination\n" +
		"Mastery XP:  4000\n" +
		"Mastery:     14/20\n" +
		"Progress:    1/2\n\n"
	if output != want {
		t.Fatalf("output:\n%s\nwant:\n%s", output, want)
	}
}

func TestCompletedChallengeOutputFallbacks(t *testing.T) {
	useLocalization(t, nil)
	for _, tc := range []struct{ name, challengeType, location, mission, mastery string }{
		{"global", "global", "Global", "Global", "N/A"},
		{"unknown mission", "contract", "LOCATION_UNKNOWN", "Unknown", "Unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			challenge := ChallengeItem{Id: "done", Name: "UNKNOWN_NAME", Description: "UNKNOWN_DESCRIPTION", Type: tc.challengeType, Location: tc.location}
			output := captureOutput(t, func() {
				printCompletedChallenge(challenge, map[string]ChallengeItem{"done": challenge}, nil,
					Objectives{"done": {Completed: true}}, PlayerProgression{}, nil)
			})
			for _, line := range []string{
				"Completed:   UNKNOWN_NAME\n", "Description: UNKNOWN_DESCRIPTION\n",
				"Mission:     " + tc.mission + "\n", "Location:    " + tc.location + "\n",
				"Mastery:     " + tc.mastery + "\n", "Progress:    1/1\n",
			} {
				if !strings.Contains(output, line) {
					t.Errorf("missing %q in output:\n%s", line, output)
				}
			}
		})
	}
}
