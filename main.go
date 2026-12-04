package main

import (
    "fmt"
    "os"
	"encoding/json/v2"
	"log"
)

type PlayerProfile struct {
	Extensions Extensions
}

type Extensions struct {
	ChallengeProgression Objectives
}

type ObjectiveStatus struct {
	Completed bool
	CurrentState string
	Ticked bool
}

type Objectives map[string]ObjectiveStatus

func main() {
	var beforePlayerProfile PlayerProfile
	var afterPlayerProfile PlayerProfile

	before_content, before_err := os.ReadFile("progress-before.json")

	if before_err != nil {
		log.Fatal(before_err)
	}

	after_content, after_err := os.ReadFile("progress-after.json")

	if after_err != nil {
		log.Fatal(after_err)
	}


	if before_json_err := json.Unmarshal(before_content, &beforePlayerProfile); before_json_err != nil {
		log.Fatal(before_json_err)
	}

	if after_json_err := json.Unmarshal(after_content, &afterPlayerProfile); after_json_err != nil {
		log.Fatal(after_json_err)
	}

	before_challenge_progression := beforePlayerProfile.Extensions.ChallengeProgression
	after_challenge_progression := afterPlayerProfile.Extensions.ChallengeProgression

	var diff []string

	for id, status := range after_challenge_progression {
		if status.Completed != before_challenge_progression[id].Completed {
			diff = append(diff, id)
		}
	}

	for _, challenge_id := range diff {
		fmt.Println(challenge_id)
	}
}
