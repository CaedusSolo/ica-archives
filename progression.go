package main

import (
	"slices"
	"time"
)

func detectChallengeCompletions(before, after Objectives, observedAt time.Time) []ChallengeCompletion {
	ids := newlyCompletedChallenges(before, after)
	slices.Sort(ids)
	events := make([]ChallengeCompletion, 0, len(ids))
	for _, id := range ids {
		events = append(events, ChallengeCompletion{ChallengeID: id, ObservedAt: observedAt.UTC()})
	}
	return events
}

func newlyCompletedChallenges(before, after Objectives) []string {
	var diff []string

	for id, status := range after {
		if status.Completed && !before[id].Completed {
			diff = append(diff, id)
		}
	}

	return diff
}

func getMissionProgress(
	mission MissionMetadata,
	location string,
	challenges map[string]ChallengeItem,
	progression Objectives,
) (int, int) {
	completed := 0
	total := 0

	for id, challenge := range challenges {
		if challenge.Location != location {
			continue
		}

		if !isChallengeForMission(challenge, mission) {
			continue
		}
		total++

		if progression[id].Completed {
			completed++
		}
	}

	return completed, total
}
