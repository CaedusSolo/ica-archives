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
