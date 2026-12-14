package main

// ====================
// Player profile models
// ====================

type PlayerProfile struct {
	Extensions Extensions
}

type Extensions struct {
	ChallengeProgression Objectives
}

type ObjectiveStatus struct {
	Completed    bool
	CurrentState string
	Ticked       bool
}

type Objectives map[string]ObjectiveStatus

type Rewards struct {
	MasteryXP int
}

// ====================
// Challenge models
// ====================

type ChallengeFile struct {
	Metadata       ChallengeMetadata `json:"meta"`
	ChallengeGroup []ChallengeGroup  `json:"groups"`
}

type ChallengeMetadata struct {
	Location string `json:"Location"`
}

type ChallengeGroup struct {
	Name       string
	Category   string `json:"CategoryId"`
	Challenges []ChallengeItem
}

type ChallengeItem struct {
	Id          string
	Name        string
	Description string
	Type        string
	Category    string
	Location    string
	Rewards     Rewards
}

// ====================
// Mission models
// ====================

type MissionFile struct {
	Metadata MissionMetadata
}

type MissionMetadata struct {
	Title string
}

// ====================
// Localization models
// ====================

type LocalizationFile struct {
	Data []LocalizationItem `json:"data"`
}

type LocalizationItem struct {
	Hash uint32 `json:"hash"`
	Text string `json:"text"`
}
