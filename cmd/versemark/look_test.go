package main

import (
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
	})
}
