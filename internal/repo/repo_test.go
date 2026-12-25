package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 3, 1, 9, 0, 0, 0, time.FixedZone("", 3*3600))

// sample has a side branch: 0-1-2-4 with 3 on 1, merged by 4.
func sample(t *testing.T) (string, []Hash) {
	t.Helper()
	dir := t.TempDir()
	b, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	b.Remote("git@example.com:shop/tea.git")
	at := func(i int) time.Time { return start.Add(time.Duration(i) * time.Hour) }
	c := []Hash{b.Commit("Ada Example", at(0), "feat: one\n\nbody\n\nRefs: #1")}
	c = append(c, b.Commit("Ada Example", at(1), "fix: two", c[0]))
	c = append(c, b.Commit("Sam Example", at(2), "fix: three", c[1]))
	c = append(c, b.Commit("Ada Example", at(3), "feat: side", c[1]))
	c = append(c, b.Commit("Sam Example", at(4), "Merge side", c[2], c[3]))
	b.Tag("v1.0.0", c[0], "first")
	b.Tag("v1.0.1", c[1], "")
	b.Tag("group/x", c[2], "")
	if err := b.Finish(c[4]); err != nil {
		t.Fatal(err)
	}
	return dir, c
}

func check(t *testing.T, dir string, c []Hash) {
	t.Helper()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	head, branch, err := r.Head()
	if err != nil || head != c[4] || branch != "main" {
		t.Fatalf("head: %v %q %v", head, branch, err)
	}
	log, err := r.Log(head, 100)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, x := range log {
		subject, _, _ := strings.Cut(x.Message, "\n")
		got = append(got, subject)
	}
	if s := strings.Join(got, ", "); s != "Merge side, feat: side, fix: three, fix: two, feat: one" {
		t.Errorf("log: %s", s)
	}
	last := log[4]
	if last.Author != "Ada Example" || !last.Date.Equal(start) || last.Date.Hour() != 9 || last.Message != "feat: one\n\nbody\n\nRefs: #1" {
		t.Errorf("%+v", last)
	}
	tags, err := r.Tags()
	if err != nil || len(tags) != 3 || tags[1].Name != "v1.0.0" || tags[1].Commit != c[0] || tags[1].Date.IsZero() || !tags[2].Date.IsZero() {
		t.Errorf("tags: %+v %v", tags, err)
	}
	if r.Remote() != "git@example.com:shop/tea.git" {
		t.Errorf("remote: %s", r.Remote())
	}
}

func TestLooseObjects(t *testing.T) {
	dir, c := sample(t)
	check(t, dir, c)
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	check(t, sub, c)                        // from a folder inside
	check(t, filepath.Join(dir, ".git"), c) // and as a bare one
}
