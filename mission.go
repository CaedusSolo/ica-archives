package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

func loadMissions(home string) map[string]MissionMetadata {
	contracts := make(map[string]MissionMetadata)
	root := filepath.Join(home, "peacock", "contractdata")
	walkData(root, func(path string) {
		name := strings.ToUpper(filepath.Base(path))
		if filepath.Ext(path) != ".json" || strings.HasPrefix(name, "_") ||
			strings.Contains(name, "LEGACY") || strings.Contains(name, "PRO1") || strings.HasPrefix(name, "H2_") {
			return
		}
		contract, err := loadMissionFile(path)
		if err != nil {
			log.Printf("Cannot load contract: %v", err)
			return
		}
		addContract(contracts, contract.Metadata, path)
	})
	loadLocalContracts(home, contracts)
	return contracts
}

func loadLocalContracts(home string, contracts map[string]MissionMetadata) {
	root := filepath.Join(home, "peacock", "contracts")
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return
	}
	walkData(root, func(path string) {
		ext := filepath.Ext(path)
		if ext != ".json" && ext != ".ocre" {
			return
		}
		file, err := loadMissionFile(path)
		if err != nil {
			log.Printf("Cannot load local contract: %v", err)
			return
		}
		addContract(contracts, file.Metadata, path)
	})
}

func addContract(contracts map[string]MissionMetadata, contract MissionMetadata, path string) {
	contract.Title = resolveLocalization(contract.Title)
	if old, exists := contracts[contract.Id]; exists {
		if !reflect.DeepEqual(old, contract) {
			log.Printf("Conflicting contract %s in %s; keeping the first definition", contract.Id, path)
		}
		return
	}
	contracts[contract.Id] = contract
}

func loadMissionFile(path string) (MissionFile, error) {
	var file MissionFile
	if err := loadJSON(path, &file); err != nil {
		return file, err
	}
	if file.Metadata.Id == "" || file.Metadata.Title == "" || file.Metadata.Type == "" {
		return file, fmt.Errorf("missing contract ID, title or type in %s", path)
	}
	return file, nil
}
