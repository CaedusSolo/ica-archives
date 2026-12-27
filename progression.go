package main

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
