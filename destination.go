package main

func getDestinationProgress(location string, challenges map[string]ChallengeItem, progression Objectives) (int, int) {
	completed := 0
	total := 0

	for id, challenge := range challenges {
		if challenge.Location != location {
			continue
		}
		total++

		if progression[id].Completed {
			completed++
		}
	}

	return completed, total
}
