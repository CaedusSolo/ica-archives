package main

import (
	"strings"
	"testing"
)

func TestLoadLocalizationCombinesPeacockEnglish(t *testing.T) {
	home := t.TempDir()
	base := writeFixture(t, home, "localization.json", `{"data":[{"hash":3421780262,"text":"Base title"}]}`)
	writeFixture(t, home, "peacock/resources/locale.json", `{
		"english":{"123456789":"Override title","UI_PEACOCK_BLUEBERRYBUSH":"The PurpleKey Peril","UI_PEACOCK_ROCCO":"The McVeigh Ascension","UI_PEACOCK_SATANTA":"The Jeffrey Consolation"},
		"french":{"UI_PEACOCK_ROCCO":"French title","UI_FRENCH_ONLY":"French only"}
	}`)
	lookup, err := loadLocalization(home, base)
	if err != nil {
		t.Fatal(err)
	}
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	localization_lookup = lookup
	for key, want := range map[string]string{
		"123456789": "Override title", "UI_PEACOCK_BLUEBERRYBUSH": "The PurpleKey Peril",
		"UI_PEACOCK_ROCCO": "The McVeigh Ascension", "UI_PEACOCK_SATANTA": "The Jeffrey Consolation", "UI_FRENCH_ONLY": "UI_FRENCH_ONLY",
	} {
		if got := resolveLocalization(key); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}

func TestOptionalPeacockLocalization(t *testing.T) {
	for _, contents := range []string{"", `{`, `{"english":{"123456789":""}}`, `{"french":{"123456789":"French title"}}`} {
		home := t.TempDir()
		base := writeFixture(t, home, "localization.json", `{"data":[{"hash":3421780262,"text":"Base title"}]}`)
		if contents != "" {
			writeFixture(t, home, "peacock/resources/locale.json", contents)
		}
		lookup, err := loadLocalization(home, base)
		if err != nil || lookup[3421780262] != "Base title" {
			t.Fatalf("%q: base translation lost: %v, %v", contents, lookup, err)
		}
	}
}

func TestUntranslatedDisplayFallbacks(t *testing.T) {
	useLocalization(t, nil)
	challenge := ChallengeItem{Id: "football-id", Name: "UI_CHALLENGES_SAPIENZA_FOOTBALL_NAME", Description: "UI_CHALLENGES_SAPIENZA_FOOTBALL_DESC"}
	if got := challengeDisplayName(challenge); got != challenge.Name {
		t.Fatal(got)
	}
	if got := challengeDisplayDescription(challenge); got != challenge.Description {
		t.Fatal(got)
	}
	if got := missionDisplayTitle(MissionMetadata{Id: "mission-id", Title: "UI_MISSING_MISSION"}); got != "UI_MISSING_MISSION" {
		t.Fatal(got)
	}
	for _, raw := range []string{"CHALLENGEPACK_ARGENTUM_WRAPPER_NAME", "Challenges_ET_Clerico_005", "$loc UI_MISSING"} {
		if got := displayLocalization(raw, "Unavailable"); got != raw {
			t.Fatalf("raw key lost: %s", got)
		}
	}
	if got := displayLocalization("", "Unavailable"); got != "Unavailable" {
		t.Fatal(got)
	}
	useLocalization(t, map[string]string{"UI_EMPTY_TRANSLATION": ""})
	if got := displayLocalization("UI_EMPTY_TRANSLATION", "Unavailable"); got != "UI_EMPTY_TRANSLATION" {
		t.Fatal(got)
	}
	if got := displayLocalization("A literal title", "Unavailable"); got != "A literal title" {
		t.Fatal(got)
	}
	if !strings.HasPrefix(resolveLocalization(challenge.Name), "UI_") {
		t.Fatal("raw resolver should preserve unresolved keys for diagnostics")
	}
}

func TestLocalization(t *testing.T) {
	// 0xcbf43926 is the standard CRC-32 check value for "123456789".
	path := writeFixture(t, t.TempDir(), "localization.json", `{"data":[{"hash":3421780262,"text":"Localized title"}]}`)
	file, err := loadLocalizationFile(path)
	if err != nil {
		t.Fatal(err)
	}
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	localization_lookup = buildLocalizationLookup(file)
	for raw, want := range map[string]string{"123456789": "Localized title", "UNKNOWN_KEY": "UNKNOWN_KEY", "": ""} {
		if got := resolveLocalization(raw); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

func TestFormatLocationName(t *testing.T) {
	for raw, want := range map[string]string{
		"LOCATION_PARENT_PARIS": "Paris", "LOCATION_PARENT_NEWZEALAND": "Hawke's Bay",
		"LOCATION_UNKNOWN": "LOCATION_UNKNOWN", "": "",
	} {
		if got := formatLocationName(raw); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

func TestStripListTags(t *testing.T) {
	for input, want := range map[string]string{
		"<li>First objective</li><li>Second objective</li>": "First objective Second objective",
		"  <li>First</li>\n<li>Second</li>  ":               "First \nSecond",
		"<li>Single objective.</li>":                        "Single objective.",
		" Plain text ":                                      "Plain text", "": "", "<li></li>": "",
	} {
		if got := stripListTags(input); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}

func TestChallengeListFormattingOnlySpecialCasesTheClassics(t *testing.T) {
	useLocalization(t, map[string]string{
		"CLASSICS_NAME": "The Classics",
		"CLASSICS_DESC": "Complete the classics. <li>Silent Assassin</li>\r\n\t<li>Silent Assassin, Suit Only</li>\n<li>Sniper Assassin</li><li>Suit Only</li>",
	})
	for _, tc := range []struct {
		name, description, want string
	}{
		{"CLASSICS_NAME", "CLASSICS_DESC", "Complete the classics. Silent Assassin; Silent Assassin, Suit Only; Sniper Assassin; Suit Only"},
		{"The Classics", "<li>First.</li>\n<li>Second</li>\n<li>Third.</li>", "First. Second; Third."},
		{"The Classics", "<li>First; </li>\n<li>Second</li>", "First; Second"},
		{"The Classics", "<li>Only item</li>", "Only item"},
		{"The Classics", "Raw description", "Raw description"},
		{"Other challenge", "<li>First.</li><li>Second.</li>", "First. Second."},
		{"Other challenge", "<li>First</li>\n<li>Second</li>", "First \nSecond"},
	} {
		got := challengeDisplayDescription(ChallengeItem{Name: tc.name, Description: tc.description})
		if got != tc.want {
			t.Errorf("%s / %q: got %q, want %q", tc.name, tc.description, got, tc.want)
		}
	}
}
