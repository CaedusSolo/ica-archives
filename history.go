package main

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const completionHistoryVersion = 1

// HistoryStore has a single writer: the monitoring loop. Failed saves leave the
// in-memory history dirty so the next poll can retry without reprinting events.
type HistoryStore struct {
	path    string
	history CompletionHistory
	seen    map[string]bool
	dirty   bool
}

func profileID(profilePath string) string {
	return strings.TrimSuffix(filepath.Base(profilePath), filepath.Ext(profilePath))
}

func completionHistoryPath(configDir, profilePath string, testMode bool) string {
	source := "peacock"
	if testMode {
		source = "peacock-test"
	}
	return filepath.Join(configDir, "ica-archives", "history", source, profileID(profilePath)+".json")
}

func openHistoryStore(path, playerID string) (*HistoryStore, error) {
	history := CompletionHistory{Version: completionHistoryVersion, PlayerID: playerID, Completions: []ChallengeCompletion{}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("reading history %s: %w", path, err)
	}
	if err == nil {
		// Decode into a zero value so absent version/player fields are rejected.
		history = CompletionHistory{}
		if err := json.Unmarshal(data, &history); err != nil {
			return nil, fmt.Errorf("parsing history %s: %w", path, err)
		}
	}
	if history.Version != completionHistoryVersion {
		return nil, fmt.Errorf("unsupported history version %d in %s", history.Version, path)
	}
	if history.PlayerID != playerID {
		return nil, fmt.Errorf("history player %q does not match %q in %s", history.PlayerID, playerID, path)
	}
	store := &HistoryStore{path: path, history: history, seen: make(map[string]bool)}
	for _, event := range history.Completions {
		if event.ChallengeID == "" || event.ObservedAt.IsZero() || store.seen[event.ChallengeID] {
			return nil, fmt.Errorf("invalid or duplicate completion record in %s", path)
		}
		store.seen[event.ChallengeID] = true
	}
	return store, nil
}

// Record retains only the first observed completion for each challenge. Calling
// it with no new events also retries a previous failed write.
func (store *HistoryStore) Record(events []ChallengeCompletion) error {
	for _, event := range events {
		if event.ChallengeID == "" || event.ObservedAt.IsZero() {
			return fmt.Errorf("cannot record completion without a challenge ID and observation time")
		}
	}
	for _, event := range events {
		if store.seen[event.ChallengeID] {
			continue
		}
		event.ObservedAt = event.ObservedAt.UTC()
		store.history.Completions = append(store.history.Completions, event)
		store.seen[event.ChallengeID] = true
		store.dirty = true
	}
	if !store.dirty {
		return nil
	}
	if err := writeCompletionHistory(store.path, store.history); err != nil {
		return err
	}
	store.dirty = false
	return nil
}

func writeCompletionHistory(path string, history CompletionHistory) error {
	data, err := json.Marshal(history)
	if err != nil {
		return fmt.Errorf("encoding completion history: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("creating history directory: %w", err)
	}
	// Use the same directory so rename atomically replaces the previous file.
	file, err := os.CreateTemp(filepath.Dir(path), ".history-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temporary history: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("writing history: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("syncing history: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("closing history: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replacing history %s: %w", path, err)
	}
	return nil
}

// Query does not mutate stored records. Unknown catalog IDs remain visible in
// the unfiltered view; they cannot be assigned to a destination reliably.
func (store *HistoryStore) Query(catalog Catalog, destinationID string) []HistoryEntry {
	entries := make([]HistoryEntry, 0, len(store.history.Completions))
	for _, event := range store.history.Completions {
		challenge, known := catalog.Challenges[event.ChallengeID]
		destination := ""
		if known {
			destination = challengeDestination(challenge, catalog.Locations)
		}
		if destinationID != "" && (!known || destination != destinationID) {
			continue
		}
		entry := HistoryEntry{ChallengeCompletion: event, Name: event.ChallengeID, Known: known, DestinationID: destination}
		if known {
			entry.Name = challengeDisplayName(challenge)
			entry.Description = challengeDisplayDescription(challenge)
			entry.Mission = resolveMissionName(challenge, catalog.Contracts)
			entry.Location = challenge.Location
			if challenge.Type == "global" {
				entry.Location = "Global"
			}
			entry.Category = challenge.Category
			entry.Modes = slices.Clone(challenge.Modes)
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(a, b HistoryEntry) int {
		if order := b.ObservedAt.Compare(a.ObservedAt); order != 0 {
			return order
		}
		return cmp.Compare(a.ChallengeID, b.ChallengeID)
	})
	return entries
}

func printCompletionHistory(entries []HistoryEntry) {
	fmt.Println("Challenge completion history (first observed; newest first)")
	if len(entries) == 0 {
		fmt.Println("No recorded challenge completions match this view.")
		return
	}
	for _, entry := range entries {
		fmt.Printf("\nObserved:    %s\n", entry.ObservedAt.Format(time.RFC3339Nano))
		fmt.Printf("Completed:   %s\n", completed_color.Sprint(entry.Name))
		if !entry.Known {
			fmt.Println("Details:     Challenge metadata unavailable.")
			continue
		}
		fmt.Printf("Description: %s\n", description_color.Sprint(entry.Description))
		fmt.Printf("Applicable missions: %s\n", mission_color.Sprint(entry.Mission))
		fmt.Printf("Applicable modes:    %s\n", formatModes(entry.Modes))
		fmt.Printf("Location:    %s\n", location_color.Sprint(entry.Location))
		fmt.Printf("Category:    %s\n", category_color.Sprint(entry.Category))
	}
}
