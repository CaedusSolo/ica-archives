package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"hash/crc32"
	"io/fs"
	"path/filepath"
)

var localization_lookup map[uint32]string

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

type LocalizationFile struct {
	Data []LocalizationItem `json:"data"`
}

type LocalizationItem struct {
	Hash uint32 `json:"hash"`
	Text string `json:"text"`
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
	Category string
}


// ====================
// Utility
// ====================
//

// ====================
// File loading
// ====================
//
func loadChallenges() {
	home, err := os.UserHomeDir()

	if (err != nil) {
		log.Fatal(err)
	}

	peacock_root_path := filepath.Join(home, "peacock", "contractdata")
	
	err = filepath.WalkDir(peacock_root_path, func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}

		if !dir.IsDir() {
			parent_dir := filepath.Base(filepath.Dir(path))
			expected_name := "_" + parent_dir + "_CHALLENGES.json"

			if dir.Name() == expected_name {
				fmt.Println("File:", path)
			}
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the path: %v\n", err)
	}

}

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

func loadLocalizationFile(path string) (LocalizationFile, error) {
	var localizationFile LocalizationFile

	content, err := os.ReadFile(path)
	if err != nil {
		return localizationFile, err
	}

	err = json.Unmarshal(content, &localizationFile)
	return localizationFile, err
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
			challenge.Category = group.Category
			lookup[challenge.Id] = challenge // populate lookup with challenge.Id as the key and challenge as the value
		}
	}

	return lookup
}

func buildLocalizationLookup(file LocalizationFile) map[uint32]string {
	lookup := make(map[uint32]string)

	for _, entry := range file.Data {
		lookup[entry.Hash] = entry.Text
	}

	return lookup
}

func formatChallengeName(rawName string) string {
	hash := crc32.ChecksumIEEE([]byte(rawName))

	return localization_lookup[hash]
}

// ====================
// Entry point
// ====================

func main() {
	loadChallenges()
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

	localizationFile, err := loadLocalizationFile("localization.json")
	if err != nil {
		log.Fatal(err)
	}

	diff := compareProgression(
		beforeProfile.Extensions.ChallengeProgression,
		afterProfile.Extensions.ChallengeProgression,
	)

	challenge_lookup := buildChallengeLookup(challengeFile)
	localization_lookup = buildLocalizationLookup(localizationFile)

	for _, id := range diff {
		if challenge, exists := challenge_lookup[id]; exists {
			formatted_name := formatChallengeName(challenge.Name)
			fmt.Printf("[%s] %s\n", challenge.Category, formatted_name)
		} else {
			fmt.Println(id)
		}
	}
}
