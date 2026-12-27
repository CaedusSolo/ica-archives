package main

import (
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, root, name, contents string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// Tests that replace package globals must remain sequential.
func useLocalization(t *testing.T, entries map[string]string) {
	t.Helper()
	previous := localization_lookup
	t.Cleanup(func() { localization_lookup = previous })
	localization_lookup = make(map[uint32]string)
	for key, value := range entries {
		localization_lookup[crc32.ChecksumIEEE([]byte(key))] = value
	}
}
