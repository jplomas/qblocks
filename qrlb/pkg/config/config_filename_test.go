// Modified for QRL v2.0. QRL changes copyright (c) 2026 The QRL Developers.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigFilePreference(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, configFilename)
	legacy := filepath.Join(dir, legacyConfigFilename)
	check := func(want string) {
		t.Helper()
		if got := configFileIn(dir); got != want {
			t.Fatalf("configFileIn returned %q, want %q", got, want)
		}
	}
	check(current)
	if err := os.WriteFile(legacy, nil, 0600); err != nil {
		t.Fatal(err)
	}
	check(legacy)
	if err := os.WriteFile(current, nil, 0600); err != nil {
		t.Fatal(err)
	}
	check(current)
}
