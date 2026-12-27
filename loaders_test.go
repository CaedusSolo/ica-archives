package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadersRejectInvalidFiles(t *testing.T) {
	loaders := []struct {
		name  string
		load  func(string) error
		empty string
	}{
		{"profile", func(path string) error { _, err := loadPlayerProfile(path); return err }, `{"Extensions":{}}`},
		{"challenges", func(path string) error { _, err := loadChallengeFile(path); return err }, `{"groups":[]}`},
		{"mission", func(path string) error { _, err := loadMissionFile(path); return err }, `{"Metadata":{}}`},
		{"localization", func(path string) error { _, err := loadLocalizationFile(path); return err }, `{"data":[]}`},
	}
	for _, loader := range loaders {
		t.Run(loader.name, func(t *testing.T) {
			for _, contents := range []string{`{`, loader.empty, `null`} {
				path := writeFixture(t, t.TempDir(), "invalid.json", contents)
				if err := loader.load(path); err == nil {
					t.Errorf("expected error for %s", contents)
				}
			}
			if err := loader.load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
				t.Error("expected missing-file error")
			}
		})
	}
}

func TestLoadJSONErrorsIncludeContext(t *testing.T) {
	var value map[string]any
	path := filepath.Join(t.TempDir(), "missing.json")
	if err := loadJSON(path, &value); err == nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "reading "+path) {
		t.Fatalf("missing file error lost context or cause: %v", err)
	}
	path = writeFixture(t, t.TempDir(), "broken.json", `{`)
	if err := loadJSON(path, &value); err == nil || !strings.Contains(err.Error(), "parsing "+path) {
		t.Fatalf("parse error lost context: %v", err)
	}
}
