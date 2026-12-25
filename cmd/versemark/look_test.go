package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLook(t *testing.T) {
	try(t, demoDir(t), []use{
		{"next DIR", 0, "breaks something"},
		{"next -tag DIR", 0, "v2.0.0\n"},
		{"next -tag -pre rc DIR", 0, "v2.0.0-rc.1\n"},
		{"next DIR -format json", 0, `"level": "major"`},
		{"next -pre 1 DIR", 1, "not a word"},
		{"next DIR DIR", 1, "one folder"},
		{"next DIR/gone", 1, "gone"},
		{"next -max-commits 3 DIR", 1, "more than 3"},
		{"notes DIR", 0, "### Breaking changes\n\n- **orders:** order numbers start at 1"},
		{"notes -title -release v0.2.1 DIR", 0, "## [0.2.1](https://git.example.com/teahouse/kettle/compare/v0.2.0...v0.2.1)"},
		{"notes -release v7 DIR", 1, `no release "v7"`},
		{"releases DIR", 0, "too small, v1.2.0 would fit"},
		{"releases -strict DIR", 1, "too small"},
		{"check DIR", 1, "breaking-lost"},
		{"check -all -format markdown DIR", 1, "**bad**"},
		{"check -format xml DIR", 2, "table, markdown or json"},
		{"rules", 0, "revert-blind"},
	})
}

func TestCheckMessage(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"good": "fix: close the lid\n# a comment of git\n", "bad": "closed", "warn": "fix: bug"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	try(t, dir, []use{
		{"check -message DIR/good DIR", 0, "1 message, 0 with remarks"},
		{"check -message DIR/bad DIR", 1, "no-type"},
		{"check -message DIR/warn DIR", 0, "vague"},
		{"check -strict -message DIR/warn DIR", 1, "vague"},
		{"check -message DIR/gone DIR", 1, "gone"},
	})
}
