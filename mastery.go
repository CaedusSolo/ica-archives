package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log"
	"path/filepath"
	"reflect"
	"strings"
)

// Peacock defaults to 20 when a mastery package omits MaxLevel.
const defaultMasteryMaxLevel = 20

func loadMasteries(home string) map[string]MasteryFile {
	lookup := make(map[string]MasteryFile)
	walkData(filepath.Join(home, "peacock", "contractdata"), func(path string) {
		if !strings.HasSuffix(path, "_MASTERY.json") {
			return
		}
		mastery, err := loadMasteryFile(path)
		if err != nil {
			log.Printf("Cannot load mastery file: %v", err)
			return
		}
		if !supportsH3(mastery.GameVersions) {
			return
		}
		if old, exists := lookup[mastery.LocationId]; exists {
			previous, incoming := old, mastery
			previous.GameVersions, incoming.GameVersions = nil, nil
			if !reflect.DeepEqual(previous, incoming) {
				log.Printf("Conflicting mastery for %s in %s; keeping the first definition", mastery.LocationId, path)
			}
			return
		}
		lookup[mastery.LocationId] = mastery
	})
	return lookup
}

// Normal destinations have Level/Xp; Sniper locations contain rifle-keyed records.
func (mastery *LocationMastery) UnmarshalJSON(input []byte) error {
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(input, &fields); err != nil {
		return err
	}
	if _, exists := fields["Level"]; exists {
		type plain LocationMastery
		var level plain
		if err := json.Unmarshal(input, &level); err != nil {
			return err
		}
		*mastery = LocationMastery(level)
		return nil
	}
	var tracks map[string]MasteryLevel
	if err := json.Unmarshal(input, &tracks); err != nil {
		return err
	}
	*mastery = LocationMastery{Tracks: tracks}
	return nil
}

func loadMasteryFile(path string) (MasteryFile, error) {
	var mastery MasteryFile
	if err := loadJSON(path, &mastery); err != nil {
		return mastery, err
	}
	if mastery.LocationId == "" || mastery.MaxLevel < 0 {
		return mastery, fmt.Errorf("invalid location or maximum mastery level in %s", path)
	}
	if mastery.MaxLevel == 0 {
		mastery.MaxLevel = defaultMasteryMaxLevel
	}
	for i := range mastery.SubPackages {
		if mastery.SubPackages[i].Id == "" || mastery.SubPackages[i].MaxLevel < 0 {
			return mastery, fmt.Errorf("invalid mastery subpackage in %s", path)
		}
		if mastery.SubPackages[i].MaxLevel == 0 {
			mastery.SubPackages[i].MaxLevel = mastery.MaxLevel
		}
	}
	return mastery, nil
}

func formatMasteryProgress(challenge ChallengeItem, progression PlayerProgression, masteries map[string]MasteryFile) string {
	if challenge.Type == "global" {
		return "N/A"
	}

	// Prefer the parent destination; LocationId can identify a mission variant.
	for _, location_id := range []string{challenge.ParentLocationId, challenge.DestinationId, challenge.LocationId} {
		mastery, exists := masteries[location_id]
		if !exists {
			continue
		}
		current, exists := progression.Locations[location_id]
		if len(mastery.SubPackages) > 0 {
			var tracks []string
			for _, sub := range mastery.SubPackages {
				label := sub.Label
				if label == "" {
					label = sub.Id
				}
				value := "Unknown"
				if track, ok := current.Tracks[sub.Id]; ok && track.Level > 0 {
					value = fmt.Sprintf("%d/%d", track.Level, sub.MaxLevel)
				}
				tracks = append(tracks, label+": "+value)
			}
			return strings.Join(tracks, "; ")
		}
		if !exists || current.Level < 1 {
			return "Unknown"
		}
		return fmt.Sprintf("%d/%d", current.Level, mastery.MaxLevel)
	}
	return "Unknown"
}
