package main

import (
	"flag"
	"fmt"
	"github.com/fatih/color"
	"log"
	"os"
	"path/filepath"
	"time"
)

var (
	completed_color   = color.RGB(80, 220, 120)
	description_color = color.RGB(255, 165, 0)
	mission_color     = color.RGB(100, 180, 255)
	location_color    = color.RGB(242, 55, 48)
	category_color    = color.RGB(255, 195, 80)
	xp_color          = color.RGB(190, 130, 255)
	progression_color = color.RGB(66, 245, 242)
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
	"LOCATION_PARENT_COASTALTOWN":  "Sapienza",
	"LOCATION_PARENT_NORTHSEA":     "Isle of Sgail",
	"LOCATION_PARENT_NORTHAMERICA": "Whittleton Creek",
}

var mission_file_lookup = map[string]string{
	"00000000-0000-0000-0000-000000000200": "THESHOWSTOPPER",
	"00000000-0000-0000-0000-000000000600": "WORLDOFTOMORROW",
	"00000000-0000-0000-0000-000000000400": "AGILDEDCAGE",
	"db341d9f-58a4-411d-be57-0bc4ed85646b": "CLUBTWENTYSEVEN",
	"42bac555-bbb9-429d-a8ce-f1ffdf94211c": "FREEDOMFIGHTERS",
	"0e81a82e-b409-41e9-9e3b-5f82e57f7a12": "SITUSINVERSUS",
	"c65019e5-43a8-4a33-8a2a-84c750a5eeb3": "NIGHTCALL",
	"c1d015b4-be08-4e44-808e-ada0f387656f": "THEFINISHLINE",
	"422519be-ed2e-44df-9dac-18f739d44fd9": "THREEHEADEDSERPENT",
	"0fad48d7-3d0f-4c66-8605-6cbe9c3a46d7": "CHASINGAGHOST",
	"82f55837-e26c-41bf-bc6e-fa97b7981fbc": "ANOTHERLIFE",
	"b2aac100-dfc7-4f85-b9cd-528114436f6c": "SHADOWSINTHEWATER",
	"0d225edf-40cd-4f20-a30f-b62a373801d3": "THEARKSOCIETY",
	"7a03a97d-238c-48bd-bda0-e5f279569cce": "GOLDENHANDSHAKE",
	"095261b5-e15b-4ca1-9bb7-001fb85c5aaa": "THELASTRESORT",
	"7d85f2b0-80ca-49be-a2b7-d56f67faf252": "ONTOPOFTHEWORLD",
	"755984a8-fb0b-4673-8637-95cfe7d34e0f": "DEATHINTHEFAMILY",
	"ebcd14b2-0786-4ceb-a2a4-e771f60d0125": "APEXPREDATOR",
	"3d0cbb8c-2a80-442a-896b-fea00e98768c": "ENDOFANERA",
	"d42f850f-ca55-4fc9-9766-8c6a2b5c3129": "THEFAREWELL",
	"a3e19d55-64a6-4282-bb3c-d18c3f3e6e29": "UNTOUCHABLE",
}

func monitorProfile(
	profile_path string,
	all_challenges map[string]ChallengeItem,
	mission_lookup map[string]MissionMetadata,
	mastery_lookup map[string]MasteryFile,
) {
	before_profile, err := loadPlayerProfile(profile_path)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Monitoring:", profile_path)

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

		progression := before_profile.Extensions.ChallengeProgression

		for _, id := range diff {
			progression[id] = after_profile.Extensions.ChallengeProgression[id]

			challenge, exists := all_challenges[id]

			if !exists {
				fmt.Println(id)
				continue
			}

			printCompletedChallenge(
				challenge,
				all_challenges,
				mission_lookup,
				progression,
				after_profile.Extensions.Progression,
				mastery_lookup,
			)
		}

		before_profile = after_profile
	}
}

func resolveMissionName(
	challenge ChallengeItem,
	mission_lookup map[string]MissionMetadata,
) string {
	switch challenge.Type {
	case "contract":
		for _, contract_id := range challenge.InclusionData.ContractIds {
			mission, exists := mission_lookup[contract_id]

			if exists {
				return mission.Title
			}
		}

	case "location":
		for _, mission := range mission_lookup {
			if challenge.LocationId == mission.Location {
				return mission.Title
			}
		}

	case "global":
		return "Global"
	}

	return "Unknown"
}

func printCompletedChallenge(
	challenge ChallengeItem,
	all_challenges map[string]ChallengeItem,
	mission_lookup map[string]MissionMetadata,
	progression Objectives,
	mastery_progression PlayerProgression,
	mastery_lookup map[string]MasteryFile,
) {
	formatted_name := resolveLocalization(challenge.Name)

	challenge_description := stripListTags(
		resolveLocalization(challenge.Description),
	)

	mission_name := resolveMissionName(challenge, mission_lookup)
	challenge_location := challenge.Location

	if challenge.Type == "global" {
		challenge_location = "Global"
	}

	completed, total := getDestinationProgress(
		challenge_location,
		all_challenges,
		progression,
	)

	fmt.Printf("%-12s %s\n", "Completed:", completed_color.Sprint(formatted_name))
	fmt.Printf("%-12s %s\n", "Description:", description_color.Sprint(challenge_description))
	fmt.Printf("%-12s %s\n", "Mission:", mission_color.Sprint(mission_name))
	fmt.Printf("%-12s %s\n", "Location:", location_color.Sprint(challenge_location))
	fmt.Printf("%-12s %s\n", "Category:", category_color.Sprint(challenge.Category))
	fmt.Printf("%-12s %s\n", "Mastery XP:", xp_color.Sprintf("%d", challenge.Rewards.MasteryXP))
	fmt.Printf("%-12s %s\n", "Mastery:", progression_color.Sprint(formatMasteryProgress(challenge, mastery_progression, mastery_lookup)))
	fmt.Printf("%-12s %s\n\n", "Progress:", progression_color.Sprintf("%d/%d", completed, total))
}

func main() {
	test_mode := flag.Bool("test", false, "Enable test mode")
	flag.Parse()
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
	mastery_lookup := loadMasteries(home)

	var profile_path string

	if *test_mode {
		profile_path = filepath.Join(
			home, "peacock-test", "userdata", "users",
			"c291cd1f-35a2-4d6e-8ab3-4ce4852724a3.json",
		)
	} else {
		profile_path, err = findPlayerProfile(home)
		if err != nil {
			log.Fatal(err)
		}
	}

	monitorProfile(profile_path, all_challenges, mission_lookup, mastery_lookup)
}
