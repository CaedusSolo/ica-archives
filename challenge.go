package main

import (
	"fmt"
	"log"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

func loadChallenges(home string) map[string]ChallengeItem {
	challenges := make(map[string]ChallengeItem)
	root := filepath.Join(home, "peacock", "contractdata")
	walkData(root, func(path string) {
		if !strings.HasSuffix(path, "_CHALLENGES.json") {
			return
		}
		file, err := loadChallengeFile(path)
		if err != nil {
			log.Printf("Cannot load challenge file: %v", err)
			return
		}
		if !supportsH3(file.Metadata.GameVersions) {
			return
		}
		for id, challenge := range buildChallengeLookup(file) {
			challenge.SourcePath = path
			if old, exists := challenges[id]; exists {
				previous, incoming := old, challenge
				previous.SourcePath, incoming.SourcePath = "", ""
				previous.GameVersions, incoming.GameVersions = nil, nil
				previous.PackageLocation, incoming.PackageLocation = "", ""
				previous.PackageLocations, incoming.PackageLocations = nil, nil
				previous.DestinationId, incoming.DestinationId = "", ""
				if !reflect.DeepEqual(previous, incoming) {
					log.Printf("Conflicting challenge %s in %s and %s; keeping the first definition", id, old.SourcePath, path)
				} else if !slices.Contains(old.PackageLocations, challenge.PackageLocation) {
					old.PackageLocations = append(old.PackageLocations, challenge.PackageLocation)
					challenges[id] = old
				}
				continue
			}
			challenges[id] = challenge
		}
	})
	if len(challenges) == 0 {
		log.Print("No H3 challenges loaded")
	}
	return challenges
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
			challenge.PackageLocation = file.Metadata.Location
			challenge.PackageLocations = []string{file.Metadata.Location}
			challenge.GameVersions = file.Metadata.GameVersions
			challenge.DestinationId = file.Metadata.Location
			if challenge.ParentLocationId != "" {
				challenge.DestinationId = challenge.ParentLocationId
			}
			if strings.HasPrefix(challenge.DestinationId, "GLOBAL_") {
				challenge.DestinationId = ""
			}
			if challenge.Type == "global" {
				challenge.Location = "Global"
				challenge.DestinationId = ""
			}
			if challenge.Id == "" {
				log.Print("Skipping challenge with no ID")
				continue
			}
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

func isChallengeForMission(challenge ChallengeItem, mission MissionMetadata) bool {
	return challenge.Type != "global" && ChallengeAppliesToContract(challenge, mission, LocationIndex{}, nil)
}
