package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/repo"
)

func sample(t *testing.T) (string, *repo.Builder, repo.Hash) {
	t.Helper()
	dir := t.TempDir()
	b, err := repo.Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := b.Commit("Ada Example", time.Unix(1e9, 0), "feat: a")
	b.Tag("v1.0.0", h, "")
	h = b.Commit("Ada Example", time.Unix(2e9, 0), "fix: b", h)
	if err := b.Finish(h); err != nil {
		t.Fatal(err)
	}
	return dir, b, h
}

func TestRead(t *testing.T) {
	dir, _, _ := sample(t)
	s, err := Read(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if s.Branch != "main" || s.Commits != 2 || s.History.Next.Tag != "v1.0.1" || s.For("rc").Next.Tag != "v1.0.1-rc.1" || s.Web != "" {
		t.Errorf("%+v", s)
	}
	if n := len(s.Releases(s.History, time.Now())); n != 2 || len(s.Releases(s.History, time.Time{})) != 1 {
		t.Errorf("%d releases", n)
	}
	if _, err := Read(dir, 1); err == nil || !strings.Contains(err.Error(), "more than 1") {
		t.Error(err)
	}
}

func TestRefresh(t *testing.T) {
	dir, b, h := sample(t)
	l, err := Watch(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	changes, cancel := l.Subscribe()
	defer cancel()
	told := func() bool {
		l.Refresh()
		select {
		case <-changes:
			return true
		default:
			return false
		}
	}
	if told() {
		t.Error("told about nothing")
	}
	b.Tag("v1.1.0", h, "")
	if s, _, _ := l.Now(); !told() || s.History.Next.Tag != "v1.0.1" {
		t.Error("an old snapshot changed or nobody was told")
	}
	if s, n, _ := l.Now(); s.History.Next.Tag != "" || n != 2 {
		t.Errorf("%+v", s.History.Next)
	}
	conf := filepath.Join(dir, config.File)
	if err := os.WriteFile(conf, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !told() || told() {
		t.Error("a broken file has to be told once")
	}
	if s, _, msg := l.Now(); s == nil || !strings.Contains(msg, config.File) {
		t.Error(msg)
	}
	if err := os.Remove(conf); err != nil {
		t.Fatal(err)
	}
	if _, _, msg := l.Now(); !told() || msg == "" {
		t.Error("mended without a word")
	}
	if _, _, msg := l.Now(); msg != "" {
		t.Error(msg)
	}
}
