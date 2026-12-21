// Package settings loads and saves the app's user settings as JSON.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Settings are the user's choices, kept between runs.
type Settings struct {
	FontReplace    bool   `json:"fontReplace"`
	ShowFullBars   bool   `json:"showFullBars"`
	QuiverSize     string `json:"quiverSize"`     // a folder of custom/options/quivers: box, hor or ver
	UseCustomFont  bool   `json:"useCustomFont"`  // guard with custom/custom.ttf instead of custom/minionpro-bold.ttf
	CustomFontName string `json:"customFontName"` // file name the user picked, for display
	ShowCombatIcon bool   `json:"showCombatIcon"` // copy custom/options/combat/icon (else noicon)
}

// Defaults are used when no settings file exists yet.
func Defaults() Settings { return Settings{FontReplace: true, QuiverSize: "box"} }

// Path is where the settings live: <user config dir>/bahui/settings.json.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("finding config dir: %w", err)
	}
	return filepath.Join(dir, "bahui", "settings.json"), nil
}

// Load reads the settings at path, returning Defaults when the file is missing.
func Load(path string) (Settings, error) {
	s := Defaults()
	b, err := os.ReadFile(path) //nolint:gosec // our own settings file in the user config dir
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("reading settings: %w", err)
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Defaults(), fmt.Errorf("parsing %s: %w", path, err)
	}
	return s, nil
}

// Save writes the settings to path, creating its directory.
func Save(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("creating settings dir: %w", err)
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding settings: %w", err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return fmt.Errorf("writing settings: %w", err)
	}
	return nil
}
