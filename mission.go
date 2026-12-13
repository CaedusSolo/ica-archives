package main

import (
	"fmt"
	"log"
	"path/filepath"
)

func loadMissions(home string) map[string]string {
	mission_lookup := make(map[string]string)

	peacock_root_path := filepath.Join(
		home, "peacock", "contractdata",
	)

	for location, file_name := range mission_file_lookup {
		pattern := filepath.Join(peacock_root_path, "*", file_name+".json")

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
