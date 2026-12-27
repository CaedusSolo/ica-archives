package main

import (
	"testing"
)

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
		" Plain text ":                                      "Plain text", "": "", "<li></li>": "",
	} {
		if got := stripListTags(input); got != want {
			t.Errorf("%q: got %q, want %q", input, got, want)
		}
	}
}
