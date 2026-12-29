package main

import (
	"flag"
	"fmt"
	"github.com/fatih/color"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	mastery_color     = color.RGB(52, 235, 171)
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

func monitorProfile(profile_path, home string, catalog Catalog, history *HistoryStore) {
	before_profile, err := loadPlayerProfile(profile_path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Monitoring:", profile_path)
	fmt.Println("Completion history:", history.path)
	for {
		time.Sleep(2 * time.Second)
		after_profile, err := loadPlayerProfile(profile_path)
		if err != nil {
			log.Println(err)
			continue
		}
		completions := detectChallengeCompletions(before_profile.Extensions.ChallengeProgression, after_profile.Extensions.ChallengeProgression, time.Now())
		if err := history.Record(completions); err != nil {
			log.Printf("Cannot save completion history; pending records remain in memory and will be retried: %v", err)
		}
		// A downloaded custom contract can arrive after startup.
		for id, history := range after_profile.Extensions.PeacockPlayedContracts {
			if _, known := catalog.Contracts[id]; !known && history != before_profile.Extensions.PeacockPlayedContracts[id] {
				loadLocalContracts(home, catalog.Contracts)
				catalog.index()
				break
			}
		}
		printProfileChanges(before_profile, after_profile, catalog, completions)
		before_profile = after_profile
	}
}

func resolveMissionName(challenge ChallengeItem, missions map[string]MissionMetadata) string {
	if challenge.Type == "global" {
		return "Global"
	}
	if len(challenge.InclusionData.ContractIds) > 0 {
		var titles []string
		for _, id := range challenge.InclusionData.ContractIds {
			title := id
			if mission, exists := missions[id]; exists {
				title = missionDisplayTitle(mission)
			}
			if !slices.Contains(titles, title) {
				titles = append(titles, title)
			}
		}
		return strings.Join(titles, "; ")
	}
	if challenge.Type == "location" || challenge.Type == "parentlocation" {
		return "Destination-wide"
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
	sniperTrack ...string,
) {
	formatted_name := challengeDisplayName(challenge)
	challenge_description := challengeDisplayDescription(challenge)

	mission_name := resolveMissionName(challenge, mission_lookup)
	challenge_location := challenge.Location

	if challenge.Type == "global" {
		challenge_location = "Global"
	}
	sniper := isSniperChallenge(challenge, mission_lookup)
	mastery := formatMasteryProgress(challenge, mastery_progression, mastery_lookup)
	if sniper {
		challenge_location = shortSniperLocation(challenge_location)
		track := defaultSniperTrack(challenge, mission_lookup, mastery_lookup)
		if len(sniperTrack) > 0 {
			track = sniperTrack[0]
		}
		mastery = formatSniperMastery(challenge, track, mastery_progression, mastery_lookup)
	}

	fmt.Printf("%-12s %s\n", "Completed:", completed_color.Sprint(formatted_name))
	fmt.Printf("%-12s %s\n", "Description:", description_color.Sprint(challenge_description))
	fmt.Printf("%-12s %s\n", "Mission:", mission_color.Sprint(mission_name))
	fmt.Printf("%-12s %s\n", "Mode:", formatModes(challenge.Modes))
	fmt.Printf("%-12s %s\n", "Location:", location_color.Sprint(challenge_location))
	fmt.Printf("%-12s %s\n", "Category:", category_color.Sprint(challenge.Category))
	if !sniper {
		fmt.Printf("%-12s %s\n", "Mastery XP:", xp_color.Sprintf("%d", challenge.Rewards.MasteryXP))
	}
	fmt.Printf("%-12s %s\n", "Mastery:", mastery_color.Sprint(mastery))
	for _, count := range challengeCounts(challenge, all_challenges, progression) {
		suffix := ""
		if count.Label != "" && !sniper {
			suffix = " (" + count.Label + ")"
		}
		fmt.Printf("%-12s %s%s\n", "Progress:", progression_color.Sprintf("%d/%d", count.Completed, count.Total), suffix)
	}
	fmt.Println()
}

func main() {
	test_mode := flag.Bool("test", false, "Enable test mode")
	summary := flag.Bool("summary", false, "Show challenge totals by mode and category, contract, Arcade and mastery progress, then exit")
	outstanding := flag.Bool("outstanding", false, "List outstanding challenges, then exit")
	history := flag.Bool("history", false, "List first-observed challenge completions, newest first, then exit")
	destination := flag.String("destination", "", "Filter --summary, --outstanding or --history by destination name or parent location ID")
	var filterInput ChallengeFilterInput
	flag.StringVar(&filterInput.Search, "search", "", "Search outstanding challenge names and descriptions (case-insensitive substring)")
	flag.StringVar(&filterInput.Mission, "mission", "", "Filter outstanding challenges by exact mission title or contract ID")
	flag.StringVar(&filterInput.Category, "category", "", "Filter outstanding challenges by category")
	flag.StringVar(&filterInput.Mode, "mode", "", "Filter outstanding challenges by applicable game mode")
	flag.Parse()
	if err := validateReportFlags(*summary, *outstanding, *history, *destination); err != nil {
		log.Fatal(err)
	}
	if err := validateChallengeFilterFlags(*outstanding, filterInput); err != nil {
		log.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	localization_lookup, err = loadLocalization(home, "localization.json")
	if err != nil {
		log.Fatal(err)
	}

	catalog := loadCatalog(home)
	destinationID := ""
	if *destination != "" {
		destinationID, err = resolveDestination(*destination, catalog)
		if err != nil {
			log.Fatal(err)
		}
	}
	filters, err := resolveChallengeFilters(catalog, destinationID, filterInput)
	if err != nil {
		log.Fatal(err)
	}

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

	if *summary || *outstanding {
		profile, err := loadPlayerProfile(profile_path)
		if err != nil {
			log.Fatal(err)
		}
		if *outstanding {
			printOutstandingReport(buildFilteredOutstandingReport(catalog, profile, filters))
		} else {
			printSummary(profile, catalog, destinationID)
		}
		return
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	store, err := openHistoryStore(completionHistoryPath(configDir, profile_path, *test_mode), profileID(profile_path))
	if err != nil {
		log.Fatal(err)
	}
	if *history {
		printCompletionHistory(store.Query(catalog, destinationID))
		return
	}
	monitorProfile(profile_path, home, catalog, store)
}
