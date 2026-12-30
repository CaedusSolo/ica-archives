package main

import (
	"fmt"
	"path/filepath"
)

func loadPlayerProfile(path string) (PlayerProfile, error) {
	var profile PlayerProfile

	if err := loadJSON(path, &profile); err != nil {
		return profile, err
	}

	if profile.Extensions.ChallengeProgression == nil {
		return profile, fmt.Errorf("missing challenge progression path in %s", path)
	}

	return profile, nil
}

func findPlayerProfile(home string) (string, error) {
	pattern := filepath.Join(home, "peacock", "userdata", "users", "*.json")

	profiles, err := filepath.Glob(pattern)
	if err != nil {
		return "", err
	}

	if len(profiles) == 0 {
		return "", fmt.Errorf("no player profile found")
	}

	return profiles[0], nil
}

func resolvePlayerProfile(home string, testMode bool) (string, error) {
	if testMode {
		return filepath.Join(home, "peacock-test", "userdata", "users", "c291cd1f-35a2-4d6e-8ab3-4ce4852724a3.json"), nil
	}
	return findPlayerProfile(home)
}
