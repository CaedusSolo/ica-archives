package main

import (
	"fmt"
	"log"
	"os"
	"time"
	"flag"
	"path/filepath"
	"github.com/fatih/color"
)
var (
    completed_color = color.RGB(80, 220, 120)
	description_color = color.RGB(255, 165, 0)
    mission_color   = color.RGB(100, 180, 255)
    category_color  = color.RGB(255, 195, 80)
    xp_color        = color.RGB(190, 130, 255)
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

var mission_file_lookup = map[string]string{
	"Paris":                "THESHOWSTOPPER",
	"Sapienza":             "WORLDOFTOMORROW",
	"Marrakesh":            "AGILDEDCAGE",
	"Bangkok":              "CLUBTWENTYSEVEN",
	"Colorado":             "FREEDOMFIGHTERS",
	"Hokkaido":             "SITUSINVERSUS",
	"Hawke's Bay":          "NIGHTCALL",
	"Miami":                "THEFINISHLINE",
	"Santa Fortuna":        "THREEHEADEDSERPENT",
	"Mumbai":               "CHASINGAGHOST",
	"Whittleton Creek":     "ANOTHERLIFE",
	"Ambrose Island":       "SHADOWSINTHEWATER",
	"Isle of Sgail":        "THEARKSOCIETY",
	"New York":             "GOLDENHANDSHAKE",
	"Haven Island":         "THELASTRESORT",
	"Dubai":                "ONTOPOFTHEWORLD",
	"Dartmoor":             "DEATHINTHEFAMILY",
	"Berlin":               "APEXPREDATOR",
	"Chongqing":            "ENDOFANERA",
	"Mendoza":              "THEFAREWELL",
	"Carpathian Mountains": "UNTOUCHABLE",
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

	// fmt.Println(stripListTags(resolveLocalization("UI_CHALLENGES_PEACOCK_47_SILENT_ASSASSIN_SUIT_DIFFICULTY_EASY_DESC")))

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
				challenge_description := stripListTags(
					resolveLocalization(challenge.Description),
				)

				challenge_location := challenge.Location
				mission_name := mission_lookup[challenge.Location]

				if challenge.Type == "global" {
					mission_name = "Global"
					challenge_location = "Global"
				}

				fmt.Printf("%-12s %s\n", "Completed:", completed_color.Sprint(formatted_name))
				fmt.Printf("%-12s %s\n", "Description:", description_color.Sprint(challenge_description))
				fmt.Printf("%-12s %s\n", "Mission:", mission_color.Sprint(mission_name))
				fmt.Printf("%-12s %s\n", "Location:", challenge_location)
				fmt.Printf("%-12s %s\n", "Category:", category_color.Sprint(challenge.Category))
				fmt.Printf("%-12s %s\n\n", "Mastery XP:", xp_color.Sprintf("%d", challenge.Rewards.MasteryXP))
				
			} else {
				fmt.Println(id)
			}
		}

		before_profile = after_profile
	}

}
