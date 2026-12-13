package main

import (
	"encoding/json/v2"
	"fmt"
	"hash/crc32"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"
)

var localization_lookup map[uint32]string

var location_lookup = map[string]string{
	"LOCATION_PARENT_ROCKY":        "Ambrose Island",
	"LOCATION_PARENT_BANGKOK":      "Bangkok",
	"LOCATION_PARENT_EDGY":         "Berlin",
	"LOCATION_PARENT_TRAPPED":      "Carpathian Mountains",
	"LOCATION_PARENT_WET":          "Chongqing",
	"LOCATION_PARENT_COLORADO":     "Colorado",
	"LOCATION_PARENT_ANCESTRAL":    "Dartmoor",
	"LOCATION_PARENT_GOLDEN":       "Dubai",
	"LOCATION_PARENT_ICA_FACILITY": "ICA Facility",
	"LOCATION_PARENT_OPULENT":      "Haven Island",
	"LOCATION_PARENT_NEWZEALAND":   "Hawke's Bay",
	"LOCATION_PARENT_HOKKAIDO":     "Hokkaido",
	"LOCATION_PARENT_MARRAKECH":    "Marrakesh",
	"LOCATION_PARENT_ELEGANT":      "Mendoza",
	"LOCATION_PARENT_MIAMI":        "Miami",
	"LOCATION_PARENT_MUMBAI":       "Mumbai",
	"LOCATION_PARENT_GREEDY":       "New York",
	"LOCATION_PARENT_PARIS":        "Paris",
	"LOCATION_PARENT_COLOMBIA":     "Santa Fortuna",
	"LOCATION_PARENT_COASTAL_TOWN": "Sapienza",
	"LOCATION_PARENT_NORTHSEA":     "Isle of Sgail",
	"LOCATION_PARENT_NORTHAMERICA": "Whittleton Creek",
}

var mission_file_lookup = map[string]string {
	"Paris": "THESHOWSTOPPER",
	"Sapienza": "WORLDOFTOMORROW",
	"Marrakesh": "AGILDEDCAGE",
	"Bangkok": "CLUBTWENTYSEVEN",
	"Colorado": "FREEDOMFIGHTERS",
	"Hokkaido": "SITUSINVERSUS",
	"Hawke's Bay": "NIGHTCALL",
	"Miami": "THEFINISHLINE",
	"Santa Fortuna": "THREEHEADEDSERPENT",
	"Mumbai": "CHASINGAGHOST",
	"Whittleton Creek": "ANOTHERLIFE",
	"Ambrose Island": "SHADOWSINTHEWATER",
	"Isle of Sgail": "THEARKSOCIETY",
	"New York": "GOLDENHANDSHAKE",
	"Haven Island": "THELASTRESORT",
	"Dubai": "ONTOPOFTHEWORLD",
	"Dartmoor": "DEATHINTHEFAMILY",
	"Berlin": "APEXPREDATOR",
	"Chongqing": "ENDOFANERA",
	"Mendoza": "THEFAREWELL",
	"Carpathian Mountains": "UNTOUCHABLE",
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
	Metadata       ChallengeMetadata         `json:"meta"`
	ChallengeGroup []ChallengeGroup `json:"groups"`
}

type LocalizationFile struct {
	Data []LocalizationItem `json:"data"`
}

type LocalizationItem struct {
	Hash uint32 `json:"hash"`
	Text string `json:"text"`
}

type ChallengeMetadata struct {
	Location string `json:"location"`
}

type ChallengeGroup struct {
	Name       string
	Category   string `json:"CategoryId"`
	Challenges []ChallengeItem
}

type ChallengeItem struct {
	Id       string
	Name     string
	Category string
	Location string
}

type MissionFile struct {
	Metadata MissionMetadata
}

type MissionMetadata struct {
	Title string
}

// ===================
// Utility
// ====================
//

func isDestinationChallengeFile(path string) bool {
	parent_dir := filepath.Base(filepath.Dir(path))
	expected_name := "_" + parent_dir + "_CHALLENGES.json"

	return filepath.Base(path) == expected_name
}

func formatLocationName(rawLocation string) string {
	if name, exists := location_lookup[rawLocation]; exists {
		return name
	}

	return rawLocation
}

func loadJSON(path string, destination any) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	err = json.Unmarshal(content, destination)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}

	return nil
}

// ====================
// File loading
// ====================

func loadChallenges(home string) map[string]ChallengeItem {
	all_challenges := make(map[string]ChallengeItem)

	excluded_dirs := map[string]bool{
		"SNUG":     true,
		"ARCADE":   true,
		"FEATURED": true,
		"GLOBAL":   true,
		"SNIPER":   true,
	}

	peacock_root_path := filepath.Join(home, "peacock", "contractdata")

	err := filepath.WalkDir(peacock_root_path, func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			log.Printf("Cannot access %s: %v", path, err)
			return nil
		}

		if dir.IsDir() && excluded_dirs[dir.Name()] {
			return filepath.SkipDir
		}

		if !dir.IsDir() && isDestinationChallengeFile(path) {
			challengeFile, err := loadChallengeFile(path)

			if err != nil {
				log.Printf("Cannot load challenge file: %v", err)
				return nil
			}

			dest_lookup := buildChallengeLookup(challengeFile)

			for id, challenge := range dest_lookup {
				all_challenges[id] = challenge // key: id, value: challenge into all_challenges
			}
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the path: %v\n", err)
	}

	if len(all_challenges) == 0 {
		log.Fatal("No challenges loaded. Terminating.")
	}

	return all_challenges
}

func findPlayerProfile(home string) (string, error) {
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

	if err := loadJSON(path, &profile); err != nil {
		return profile, err
	}

	if profile.Extensions.ChallengeProgression == nil {
		return profile, fmt.Errorf("missing challenge progression path in %s", path)
	}

	return profile, nil
}

func loadChallengeFile(path string) (ChallengeFile, error) {
	var challengeFile ChallengeFile

	if err := loadJSON(path, &challengeFile); err != nil {
		return challengeFile, err
	}

	if len(challengeFile.ChallengeGroup) == 0 {
		return challengeFile, fmt.Errorf("No challenge groups loaded in %s", path)
	}

	return challengeFile, nil
}

func loadLocalizationFile(path string) (LocalizationFile, error) {
	var localizationFile LocalizationFile

	if err := loadJSON(path, &localizationFile); err != nil {
		return localizationFile, err
	}

	if len(localizationFile.Data) == 0 {
		return localizationFile, fmt.Errorf("No localization entries found in %s", path)
	}

	return localizationFile, nil
}

func loadMissions(home string) map[string]string {
	mission_lookup := make(map[string]string)

    peacock_root_path := filepath.Join(
        home, "peacock", "contractdata",
    )

	for location, file_name := range mission_file_lookup {
		pattern := filepath.Join(peacock_root_path, "*", file_name + ".json")

        paths, err := filepath.Glob(pattern)

		if err != nil {
            log.Printf("Cannot search for mission %s: %v", file_name, err)
            continue
		}

        if len(paths) != 1 {
            log.Printf("Expected one mission file for %s, found %d",
                location, len(paths))
            continue
		}

		missionFile, err := loadMissionFile(paths[0])

		if err != nil {
			log.Println(err)
			continue
		}

		mission_lookup[location] = resolveLocalization(missionFile.Metadata.Title)
	}

	return mission_lookup // key: location name, value: mission title (eg Paris: The Showstopper)
}

func loadMissionFile(path string) (MissionFile, error) {
    var missionFile MissionFile

    if err := loadJSON(path, &missionFile); err != nil {
        return missionFile, err
    }

    if missionFile.Metadata.Title == "" {
        return missionFile, fmt.Errorf(
            "no mission title found in %s", path,
        )
    }

    return missionFile, nil
}

// ====================
// Progression
// ====================

func newlyCompletedChallenges(before, after Objectives) []string {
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
	location := formatLocationName(file.Metadata.Location)

	for _, group := range file.ChallengeGroup {
		for _, challenge := range group.Challenges {
			challenge.Category = group.Category
			challenge.Location = location
			lookup[challenge.Id] = challenge // populate lookup with challenge.Id as the key and challenge as the value
		}
	}

	return lookup
}

func buildLocalizationLookup(file LocalizationFile) map[uint32]string {
	lookup := make(map[uint32]string, len(file.Data))

	for _, entry := range file.Data {
		lookup[entry.Hash] = entry.Text
	}

	return lookup
}

func resolveLocalization(rawName string) string {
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
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	all_challenges := loadChallenges(home)

	localizationFile, err := loadLocalizationFile("localization.json")
	if err != nil {
		log.Fatal(err)
	}

	localization_lookup = buildLocalizationLookup(localizationFile)

	mission_lookup := loadMissions(home)
	// pass formatted location name to mission lookup
	// read the corresponding json file defined in mission lookup
	// get the UI_CHALLENGES_XXX Metadata.Title value
	// pass this value to resolve localization
	//
	profile_path, err := findPlayerProfile(home)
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

		diff := newlyCompletedChallenges(
			before_profile.Extensions.ChallengeProgression,
			after_profile.Extensions.ChallengeProgression,
		)

		for _, id := range diff {
			challenge, exists := all_challenges[id]
			if exists {
				formatted_name := resolveLocalization(challenge.Name)
				mission_name := mission_lookup[challenge.Location]

				fmt.Printf("Mission Name: %s, Location: %s, [%s] %s\n", mission_name, challenge.Location, challenge.Category, formatted_name)
			} else {
				fmt.Println(id)
			}
		}

		before_profile = after_profile
	}

}
