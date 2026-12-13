package main

import (
	"fmt"
	"hash/crc32"
)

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

func formatLocationName(rawLocation string) string {
	if name, exists := location_lookup[rawLocation]; exists {
		return name
	}

	return rawLocation
}
