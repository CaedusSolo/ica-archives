package main

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
)

// DesktopApp serializes reads and history writes from the webview. The frontend
// calls Refresh every two seconds; startup establishes a baseline without backfill.
type DesktopApp struct {
	mu                           sync.Mutex
	home, configDir, profilePath string
	catalog                      Catalog
	profile                      PlayerProfile
	history                      *HistoryStore
	initialized                  bool
	testMode                     bool
	revision                     uint64
	chooseLocalization           func() (string, error)
}

func desktopLocalizationPath(configDir string) (string, error) {
	candidates := []string{filepath.Join(configDir, "ica-archives", "localization.json"), "localization.json"}
	var settings desktopSettings
	if err := loadJSON(filepath.Join(configDir, "ica-archives", "desktop-settings.json"), &settings); err == nil && settings.LocalizationPath != "" {
		candidates = append([]string{settings.LocalizationPath}, candidates...)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("Cannot read desktop settings. Choose your localization export again to repair them: %w", err)
	}
	if executable, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), "localization.json"))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("Localization export not found. Choose your localization.json export to connect your archive")
}

type desktopSettings struct {
	LocalizationPath string `json:"localizationPath"`
}

func saveDesktopSettings(configDir, localizationPath string) error {
	directory := filepath.Join(configDir, "ica-archives")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(desktopSettings{LocalizationPath: localizationPath})
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".desktop-settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), filepath.Join(directory, "desktop-settings.json"))
}

func (app *DesktopApp) ChooseLocalization() (bool, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	if app.initialized {
		return false, fmt.Errorf("The profile is already connected")
	}
	if app.chooseLocalization == nil {
		return false, fmt.Errorf("File picker is not ready")
	}
	path, err := app.chooseLocalization()
	if err != nil || path == "" {
		return false, err
	}
	if _, err := loadLocalizationFile(path); err != nil {
		return false, err
	}
	if err := saveDesktopSettings(app.configDir, path); err != nil {
		return false, fmt.Errorf("Cannot remember localization export: %w", err)
	}
	return true, nil
}

func (app *DesktopApp) initialize() error {
	path, err := desktopLocalizationPath(app.configDir)
	if err != nil {
		return err
	}
	lookup, err := loadLocalization(app.home, path)
	if err != nil {
		return err
	}
	localization_lookup = lookup
	catalog := loadCatalog(app.home)
	if len(catalog.Challenges) == 0 {
		return fmt.Errorf("No challenges found. Check that Peacock is installed at %s", filepath.Join(app.home, "peacock"))
	}
	profilePath, err := resolvePlayerProfile(app.home, app.testMode)
	if err != nil {
		return fmt.Errorf("Cannot open Peacock profile: %w", err)
	}
	profile, err := loadPlayerProfile(profilePath)
	if err != nil {
		return err
	}
	history, err := openHistoryStore(completionHistoryPath(app.configDir, profilePath, app.testMode), profileID(profilePath))
	if err != nil {
		return err
	}
	app.catalog, app.profile, app.history = catalog, profile, history
	app.profilePath, app.initialized, app.revision = profilePath, true, 1
	return nil
}

func (app *DesktopApp) Refresh() (DesktopSnapshot, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	if !app.initialized {
		if err := app.initialize(); err != nil {
			return DesktopSnapshot{}, err
		}
		return app.snapshot(time.Now(), ""), nil
	}
	after, err := loadPlayerProfile(app.profilePath)
	if err != nil {
		return DesktopSnapshot{}, err
	}
	observedAt := time.Now()
	events := detectChallengeCompletions(app.profile.Extensions.ChallengeProgression, after.Extensions.ChallengeProgression, observedAt)
	warning := ""
	if err := app.history.Record(events); err != nil {
		warning = "History could not be saved. Pending records will be retried while the app is open: " + err.Error()
	}
	if !reflect.DeepEqual(app.profile.Extensions, after.Extensions) {
		for id, history := range after.Extensions.PeacockPlayedContracts {
			if _, known := app.catalog.Contracts[id]; !known && history != app.profile.Extensions.PeacockPlayedContracts[id] {
				loadLocalContracts(app.home, app.catalog.Contracts)
				app.catalog.index()
				break
			}
		}
		app.profile = after
		app.revision++
	}
	return app.snapshot(observedAt, warning), nil
}

func (app *DesktopApp) snapshot(checkedAt time.Time, warning string) DesktopSnapshot {
	statistics := buildCategoryStatistics(app.catalog, app.profile, "")
	recent := app.history.Query(app.catalog, "")
	snapshot := DesktopSnapshot{
		Revision: app.revision, CheckedAt: checkedAt, ProfileID: profileID(app.profilePath), Warning: warning, TestMode: app.testMode,
		Totals: statistics.Totals, Destinations: []DesktopDestination{}, Missions: []DesktopMission{},
		Categories: []string{}, Modes: []string{}, HistoryCount: len(recent), Recent: recent[:min(6, len(recent))],
	}
	var latestAt int64
	for id, played := range app.profile.Extensions.PeacockPlayedContracts {
		mission, exists := app.catalog.Contracts[id]
		if !exists || played.LastPlayedAt <= latestAt {
			continue
		}
		parent := app.catalog.Locations.parent(mission.Location)
		if parent == "" {
			continue
		}
		latestAt = played.LastPlayedAt
		snapshot.RecentlyPlayed = &DesktopRecentPlay{DestinationID: parent, DestinationName: app.catalog.Locations.name(parent), Mission: mission.Title, PlayedAt: time.UnixMilli(played.LastPlayedAt)}
	}
	for _, destination := range statistics.Destinations {
		snapshot.Destinations = append(snapshot.Destinations, desktopDestination(destination, app.catalog, app.profile.Extensions.Progression))
	}
	sortDesktopDestinations(snapshot.Destinations, app.catalog.Locations)
	for _, challenge := range app.catalog.Challenges {
		snapshot.Categories = append(snapshot.Categories, challengeCategory(challenge))
		if len(challenge.Modes) == 0 {
			snapshot.Modes = append(snapshot.Modes, "Unknown")
		}
		snapshot.Modes = append(snapshot.Modes, challenge.Modes...)
	}
	slices.Sort(snapshot.Categories)
	snapshot.Categories = slices.Compact(snapshot.Categories)
	slices.Sort(snapshot.Modes)
	snapshot.Modes = slices.Compact(snapshot.Modes)
	for id, mission := range app.catalog.Contracts {
		if mission.Type == "" || mission.Type == "creation" {
			continue
		}
		entry := DesktopMission{ID: id, Name: missionDisplayTitle(mission), DestinationIDs: []string{}}
		for _, contract := range missionFilterContracts(app.catalog, id, "") {
			if destination := app.catalog.Locations.parent(contract.Location); destination != "" {
				entry.DestinationIDs = append(entry.DestinationIDs, destination)
			}
		}
		slices.Sort(entry.DestinationIDs)
		entry.DestinationIDs = slices.Compact(entry.DestinationIDs)
		snapshot.Missions = append(snapshot.Missions, entry)
	}
	slices.SortFunc(snapshot.Missions, func(a, b DesktopMission) int {
		if order := cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return snapshot
}

func (app *DesktopApp) GetChallenges(filters ChallengeFilters, status string) (DesktopChallengeReport, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	report := DesktopChallengeReport{Challenges: []DesktopChallenge{}}
	if !app.initialized {
		return report, fmt.Errorf("Profile is not connected yet")
	}
	if status != "all" && status != "outstanding" && status != "completed" {
		return report, fmt.Errorf("Unknown completion status %q", status)
	}
	for _, challenge := range queryChallenges(app.catalog, filters) {
		completed := app.profile.Extensions.ChallengeProgression[challenge.Id].Completed
		report.Totals.Total++
		if completed {
			report.Totals.Completed++
		}
		if (status == "outstanding" && completed) || (status == "completed" && !completed) {
			continue
		}
		missionIDs, mission := outstandingMission(challenge, app.catalog)
		destination := challenge.Location
		if challenge.Type == "global" {
			destination = "Global"
		}
		report.Challenges = append(report.Challenges, DesktopChallenge{
			OutstandingChallenge: OutstandingChallenge{ID: challenge.Id, Name: challengeDisplayName(challenge), Description: challengeDisplayDescription(challenge), Category: challengeCategory(challenge), DestinationID: challengeDestination(challenge, app.catalog.Locations), Mission: mission, MissionIDs: missionIDs, Modes: slices.Clone(challenge.Modes)},
			Destination:          destination, Completed: completed, MasteryXP: challenge.Rewards.MasteryXP,
		})
	}
	finishTotals(&report.Totals)
	slices.SortFunc(report.Challenges, func(a, b DesktopChallenge) int {
		for _, pair := range [][2]string{{a.Destination, b.Destination}, {a.Mission, b.Mission}, {a.Name, b.Name}, {a.ID, b.ID}} {
			if order := cmp.Compare(strings.ToLower(pair[0]), strings.ToLower(pair[1])); order != 0 {
				return order
			}
		}
		return 0
	})
	return report, nil
}

func (app *DesktopApp) GetHistory(destinationID string) ([]HistoryEntry, error) {
	app.mu.Lock()
	defer app.mu.Unlock()
	if !app.initialized {
		return nil, fmt.Errorf("Profile is not connected yet")
	}
	return app.history.Query(app.catalog, destinationID), nil
}
