package main

import (
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
)

func loadChallenges(home string) map[string]ChallengeItem {
	all_challenges := make(map[string]ChallengeItem)

	excluded_dirs := map[string]bool{
		"SNUG":     true,
		"ARCADE":   true,
		"FEATURED": true,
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

		if !dir.IsDir() && (isDestinationChallengeFile(path) || isClassicChallengeFile(path)) {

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

// for each challenge file, build a lookup of challenge ID -> challenge item
func buildChallengeLookup(file ChallengeFile) map[string]ChallengeItem {
	lookup := make(map[string]ChallengeItem)
	location := formatLocationName(file.Metadata.Location)

	for _, group := range file.ChallengeGroup {
		for _, challenge := range group.Challenges {
			challenge.Category = group.Category
			challenge.Location = location
			challenge.DestinationId = file.Metadata.Location
			lookup[challenge.Id] = challenge // populate lookup with challenge.Id as the key and challenge as the value
		}
	}

	return lookup
}

func isDestinationChallengeFile(path string) bool {
	parent_dir := filepath.Base(filepath.Dir(path))
	expected_name := "_" + parent_dir + "_CHALLENGES.json"

	return filepath.Base(path) == expected_name
}

func isClassicChallengeFile(path string) bool {
	return filepath.Base(path) == "_CLASSIC_CHALLENGES.json"
}

func isChallengeForMission(
	challenge ChallengeItem,
	mission MissionMetadata,
) bool {
	if challenge.Type == "global" {
		return false
	}

	for _, contract_id := range challenge.InclusionData.ContractIds {
		if contract_id == mission.Id {
			return true
		}
	}

	switch challenge.Type {
	case "location", "parentlocation":
		return challenge.LocationId == mission.Location ||
			(challenge.ParentLocationId != "" &&
				challenge.LocationId == challenge.ParentLocationId)
	}

	return false
}
