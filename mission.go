package main

import (
	"fmt"
	"log"
	"path/filepath"
)

func loadMissions(home string) map[string]MissionMetadata {
    mission_lookup := make(map[string]MissionMetadata)

    peacock_root_path := filepath.Join(
        home, "peacock", "contractdata",
    )

    for contract_id, file_name := range mission_file_lookup {
        pattern := filepath.Join(peacock_root_path, "*", file_name+".json")

        paths, err := filepath.Glob(pattern)

        if err != nil {
            log.Printf("Cannot search for mission %s: %v", file_name, err)
            continue
        }

        if len(paths) != 1 {
            log.Printf("Expected one mission file for %s, found %d",
                file_name, len(paths))
            continue
        }

        missionFile, err := loadMissionFile(paths[0])

        if err != nil {
            log.Println(err)
            continue
        }

        mission := missionFile.Metadata

        if mission.Id != contract_id {
            log.Printf("Contract ID mismatch for %s: expected %s, found %s",
                file_name, contract_id, mission.Id)
            continue
        }

        mission.Title = resolveLocalization(mission.Title)

        mission_lookup[mission.Id] = mission
    }

    return mission_lookup // key: contract ID, value: mission metadata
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
