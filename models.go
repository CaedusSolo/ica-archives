package main

import "time"

// ChallengeFilterInput holds user-facing names; resolveChallengeFilters turns
// them into canonical values before querying the catalog.
type ChallengeFilterInput struct {
	Search, Mission, Category, Mode string
}

type ChallengeFilters struct {
	DestinationID, MissionID, Search, Category, Mode string
	GlobalOnly                                       bool
}

type DesktopDestination struct {
	DestinationCategoryStatistics
	Mastery                        string
	DisplayTitle, Country, Mission string
	Description, DescriptionSource string
	MasteryTracks                  []DesktopMasteryTrack
}

type DesktopMasteryTrack struct {
	ID, Label       string
	Level, MaxLevel int
	XP              int
	Known           bool
}

type DesktopMission struct {
	ID, Name       string
	DestinationIDs []string
}

type DesktopSnapshot struct {
	TestMode           bool
	Revision           uint64
	CheckedAt          time.Time
	ProfileID, Warning string
	Totals             ChallengeTotals
	Destinations       []DesktopDestination
	Missions           []DesktopMission
	Categories, Modes  []string
	Recent             []HistoryEntry
	HistoryCount       int
	RecentlyPlayed     *DesktopRecentPlay
}

type DesktopRecentPlay struct {
	DestinationID, DestinationName, Mission string
	PlayedAt                                time.Time
}

type DesktopChallenge struct {
	OutstandingChallenge
	Destination string
	Completed   bool
	MasteryXP   int
}

type DesktopChallengeReport struct {
	Totals     ChallengeTotals
	Challenges []DesktopChallenge
}

// ChallengeCompletion records observation time, not the game's completion time.
// Events in the same poll share a timestamp; their actual order is unknown.
type ChallengeCompletion struct {
	ChallengeID string    `json:"challengeId"`
	ObservedAt  time.Time `json:"observedAt"`
}

type CompletionHistory struct {
	Version     int                   `json:"version"`
	PlayerID    string                `json:"playerId"`
	Completions []ChallengeCompletion `json:"completions"`
}

// HistoryEntry resolves stored IDs against today's catalog for CLI and GUI use.
type HistoryEntry struct {
	ChallengeCompletion
	Name, Description, Mission, Location, Category string
	DestinationID                                  string
	Modes                                          []string
	Known                                          bool
}

// ====================
// Catalog model
// ====================

type Catalog struct {
	Challenges map[string]ChallengeItem
	Contracts  map[string]MissionMetadata
	Locations  LocationIndex
	Masteries  map[string]MasteryFile
}

// ====================
// Player profile models
// ====================

type PlayerProfile struct {
	Extensions Extensions
}

type Extensions struct {
	ChallengeProgression        Objectives
	Progression                 PlayerProgression `json:"progression"`
	PeacockPlayedContracts      map[string]ContractHistory
	PeacockEscalations          map[string]int
	PeacockCompletedEscalations []string
}

type ContractHistory struct {
	LastPlayedAt int64
	Completed    bool
	IsEscalation bool
}

type PlayerProgression struct {
	Locations map[string]LocationMastery
}

type LocationMastery struct {
	Level  int
	Xp     int
	Tracks map[string]MasteryLevel `json:"-"`
}

type MasteryLevel struct {
	Level int
	Xp    int
}

type MasteryFile struct {
	LocationId   string
	MaxLevel     int
	GameVersions []string
	SubPackages  []MasterySubPackage
}

type MasterySubPackage struct {
	Id       string
	MaxLevel int
	Label    string `json:"-"`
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

type InclusionData struct {
	ContractIds   []string
	ContractTypes []string
	Locations     []string
	GameModes     []string
	Defined       bool `json:"-"`
}

// ====================
// Challenge models
// ====================

type ChallengeFile struct {
	Metadata       ChallengeMetadata `json:"meta"`
	ChallengeGroup []ChallengeGroup  `json:"groups"`
}

type ChallengeMetadata struct {
	Location     string `json:"Location"`
	GameVersions []string
}

type ChallengeGroup struct {
	Name       string
	Category   string `json:"CategoryId"`
	Challenges []ChallengeItem
}

type ChallengeItem struct {
	Id               string
	Name             string
	Description      string
	Type             string
	Category         string
	Location         string
	LocationId       string
	ParentLocationId string
	DestinationId    string `json:"-"`
	Rewards          Rewards
	InclusionData    InclusionData
	Tags             []string
	GameVersions     []string `json:"-"`
	PackageLocation  string   `json:"-"`
	PackageLocations []string `json:"-"`
	SourcePath       string   `json:"-"`
	Modes            []string `json:"-"`
}

// ====================
// Mission models
// ====================

type MissionFile struct {
	Metadata MissionMetadata
}

type MissionMetadata struct {
	Id              string
	Title           string
	Description     string
	Location        string
	Type            string
	InGroup         string
	Gamemodes       []string
	GroupDefinition *ContractGroup
	CharacterSetup  []CharacterSetup
}

type ContractGroup struct {
	Type  string
	Order []string
}
type CharacterSetup struct {
	Mode       string
	Characters []SniperCharacter
}
type SniperCharacter struct {
	Name             string
	MandatoryLoadout []string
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
