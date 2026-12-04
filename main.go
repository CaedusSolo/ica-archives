
package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
)

// ====================
// Models
// ====================

type PlayerProfile struct {
	Extensions Extensions
}

type Extensions struct {
	ChallengeProgression Objectives
}

type ObjectiveStatus struct {
	Completed    bool
	CurrentState string
	Ticked       bool
}

type Objectives map[string]ObjectiveStatus

type ChallengeFile struct {
	Metadata       Metadata         `json:"meta"`
	ChallengeGroup []ChallengeGroup `json:"groups"`
}

type Metadata struct {
	Location string
}

type ChallengeGroup struct {
	Name       string
	Category   string `json:"CategoryId"`
	Challenges []ChallengeItem
}

type ChallengeItem struct {
	Id   string
	Name string
}

// ====================
// File loading
// ====================

func loadPlayerProfile(path string) (PlayerProfile, error) {
	var profile PlayerProfile

	content, err := os.ReadFile(path)
	if err != nil {
		return profile, err
	}

	err = json.Unmarshal(content, &profile)
	return profile, err
}

func loadChallengeFile(path string) (ChallengeFile, error) {
	var challengeFile ChallengeFile

	content, err := os.ReadFile(path)
	if err != nil {
		return challengeFile, err
	}

	err = json.Unmarshal(content, &challengeFile)
	return challengeFile, err
}

// ====================
// Progression
// ====================

func compareProgression(before, after Objectives) []string {
	var diff []string

	for id, status := range after {
		if status.Completed != before[id].Completed {
			diff = append(diff, id)
		}
	}

	return diff
}

// ====================
// Challenge definitions
// ====================

func buildChallengeLookup(file ChallengeFile) map[string]ChallengeItem {
	lookup := make(map[string]ChallengeItem)

	for _, group := range file.ChallengeGroup {
		for _, challenge := range group.Challenges {
			lookup[challenge.Id] = challenge
		}
	}

	return lookup
}

// ====================
// Entry point
// ====================

func main() {
	beforeProfile, err := loadPlayerProfile("progress-before.json")
	if err != nil {
		log.Fatal(err)
	}

	afterProfile, err := loadPlayerProfile("progress-after.json")
	if err != nil {
		log.Fatal(err)
	}

	challengeFile, err := loadChallengeFile("_PARIS_CHALLENGES.json")
	if err != nil {
		log.Fatal(err)
	}

	diff := compareProgression(
		beforeProfile.Extensions.ChallengeProgression,
		afterProfile.Extensions.ChallengeProgression,
	)

	lookup := buildChallengeLookup(challengeFile)

	for _, id := range diff {
		if challenge, exists := lookup[id]; exists {
			fmt.Println(challenge.Name)
		} else {
			fmt.Println(id)
		}
	}
}
