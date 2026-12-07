package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"hash/crc32"
	"io/fs"
	"path/filepath"
	"time"
)

var localization_lookup map[uint32]string

var location_lookup = map[string]string {
	"LOCATION_PARENT_ROCKY": "Ambrose Island",
	"LOCATION_PARENT_BANGKOK": "Bangkok",
	"LOCATION_PARENT_EDGY": "Berlin",
	"LOCATION_PARENT_TRAPPED": "Carpathian Mountains",
	"LOCATION_PARENT_WET": "Chongqing",
	"LOCATION_PARENT_COLORADO": "Colorado",
	"LOCATION_PARENT_ANCESTRAL": "Dartmoor",
	"LOCATION_PARENT_GOLDEN": "Dubai",
	"LOCATION_PARENT_ICA_FACILITY": "ICA Facility",
	"LOCATION_PARENT_OPULENT": "Haven Island",
	"LOCATION_PARENT_NEWZEALAND": "Hawke's Bay",
	"LOCATION_PARENT_HOKKAIDO": "Hokkaido",
	"LOCATION_PARENT_MARRAKECH": "Marrakesh",
	"LOCATION_PARENT_ELEGANT": "Mendoza",
	"LOCATION_PARENT_MIAMI": "Miami",
	"LOCATION_PARENT_MUMBAI": "Mumbai",
	"LOCATION_PARENT_GREEDY": "New York",
	"LOCATION_PARENT_PARIS": "Paris",
	"LOCATION_PARENT_COLOMBIA": "Santa Fortuna",
	"LOCATION_PARENT_COASTAL_TOWN": "Sapienza",
	"LOCATION_PARENT_NORTHSEA": "Isle of Sgail",
	"LOCATION_PARENT_NORTHAMERICA": "Whittleton Creek",
}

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
	Location string
}


// ====================
// Utility
// ====================
//

func isDestinationChallengeFile(path string) bool {
    parent_dir := filepath.Base(filepath.Dir(path))
    expected_name := "_" + parent_dir + "_CHALLENGES.json"

    return filepath.Base(path) == expected_name
}

func formatLocationName(rawLocation string) string {
	return location_lookup[rawLocation]
}

// ====================
// File loading
// ====================
//
func loadChallenges() map[string]ChallengeItem {
	all_challenges := make(map[string]ChallengeItem)

	excluded_dirs := map[string]bool{
		"SNUG":     true,
		"ARCADE":   true,
		"FEATURED": true,
		"GLOBAL":   true,
		"SNIPER":   true,
	}
	home, err := os.UserHomeDir()

	if (err != nil) {
		log.Fatal(err)
	}

	peacock_root_path := filepath.Join(home, "peacock", "contractdata")
	
	err = filepath.WalkDir(peacock_root_path, func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}

		if dir.IsDir() && excluded_dirs[dir.Name()] {
			return filepath.SkipDir
		}

		if !dir.IsDir() && isDestinationChallengeFile(path) {
			challengeFile, err := loadChallengeFile(path)

			if err != nil {
				log.Fatal(err)
			}

			dest_lookup := buildChallengeLookup(challengeFile)
			for id, challenge := range dest_lookup {
				all_challenges[id] = challenge
			}
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the path: %v\n", err)
	}

	return all_challenges
}

func findPlayerProfile() (string, error) {
	home, err := os.UserHomeDir()
    if err != nil {
        return "", err
    }

	pattern := filepath.Join(home, "peacock", "userdata", "users", "*.json")

	profiles, err := filepath.Glob(pattern)
    if err != nil {
        return "", err
    }

    if len(profiles) == 0 {
        return "", fmt.Errorf("no player profile found")
    }

    return profiles[0], nil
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
		if status.Completed && !before[id].Completed {
			diff = append(diff, id)
		}
	}

	return diff
}

// ====================
// Challenge definitions
// ====================

// for each challenge file, build a lookup of challenge ID -> challenge item
func buildChallengeLookup(file ChallengeFile) map[string]ChallengeItem {
	lookup := make(map[string]ChallengeItem)

	for _, group := range file.ChallengeGroup {
		for _, challenge := range group.Challenges {
			challenge.Category = group.Category
			challenge.Location = formatLocationName(file.Metadata.Location)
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

	name, exists := localization_lookup[hash]

	if !exists {
		return rawName
	}

	return name
}

// ====================
// Entry point
// ====================

func main() {
	all_challenges := loadChallenges()

	localizationFile, err := loadLocalizationFile("localization.json")
	if err != nil {
		log.Fatal(err)
	}

	localization_lookup = buildLocalizationLookup(localizationFile)

	profile_path, err := findPlayerProfile()
	if err != nil {
		log.Fatal(err)
	}

	before_profile, err := loadPlayerProfile(profile_path)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Monitoring: ", profile_path)

	for {
		time.Sleep(2 * time.Second)

		after_profile, err := loadPlayerProfile(profile_path)
		if err != nil {
			log.Println(err)
			continue
		}

		diff := compareProgression(
			before_profile.Extensions.ChallengeProgression,
			after_profile.Extensions.ChallengeProgression,
		)

		for _, id := range diff {
			if challenge, exists := all_challenges[id]; exists {
				formatted_name := formatChallengeName(challenge.Name)
				fmt.Printf("Location: %s, [%s] %s\n", challenge.Location, challenge.Category, formatted_name)
			} else {
				fmt.Println(id)
			}
		}

		before_profile = after_profile
	}

}
