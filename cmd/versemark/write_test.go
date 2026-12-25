package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangelog(t *testing.T) {
	dir := demoDir(t)
	name := filepath.Join(dir, "CHANGELOG.md")
	if err := os.WriteFile(name, []byte("# Ours\n\n## 1.0.0\n\nBy hand.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	try(t, dir, []use{
		{"changelog DIR", 0, "## [1.2.1]"},
		{"changelog -write DIR", 0, "added v0.1.0, v0.2.0, v0.2.1, v1.0.1"},
		{"changelog -write DIR", 0, "has all releases"},
		{"changelog -write -release DIR", 0, "added v2.0.0"},
	})
	b, err := os.ReadFile(name)
	if s := string(b); err != nil || !strings.HasPrefix(s, "# Ours\n\n## [2.0.0]") || strings.Count(s, "By hand.") != 1 || strings.Count(s, "\n## ") != 10 {
		t.Errorf("%v %s", err, s)
	}
	if es, _ := os.ReadDir(dir); len(es) != 2 {
		t.Error("something was left behind")
	}
}

func TestInitAndDemo(t *testing.T) {
	dir := demoDir(t)
	try(t, dir, []use{
		{"init DIR", 0, "wrote"},
		{"init DIR", 1, "there already"},
		{"next -tag DIR", 0, "v2.0.0"},
		{"demo -dir DIR", 1, "not empty"},
		{"demo", 1, "-dir"},
	})
}
