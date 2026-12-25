package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/betulaydurmuss/versemark/internal/semver"
)

func TestParse(t *testing.T) {
	c, err := Parse([]byte(`{"prefix": "", "types": [{"name": "add", "section": "New", "bump": "minor"}]}`))
	if err != nil || c.Prefix != "" || len(c.Types) != 1 || c.Type("add").Bump != semver.Minor || c.Type("feat") != nil || c.MaxHeader != 72 {
		t.Fatalf("%+v %v", c, err)
	}
	if v, ok := c.Version("1.2.3"); !ok || v.Minor != 2 {
		t.Error("tag without a prefix")
	}
	if _, ok := Default().Version("1.2.3"); ok {
		t.Error("read a tag that lacks the prefix")
	}
	for in, want := range map[string]string{
		"{\n\"prefix\": }": "line 2", `{"prefx": "v"}`: "unknown field", `{} x`: "follows", `{"first": "one"}`: "first:", `{"zeroMajor": "none"}`: "zeroMajor",
		`{"zeroMajor": "big"}`: "big", `{"maxHeader": 3}`: "maxHeader", `{"changelog": "../x"}`: "changelog", `{"repository": "/srv/x"}`: "repository",
		`{"types": [{"name": "Feat"}]}`: "small letters", `{"types": [{"name": "a"}, {"name": "a"}]}`: "twice", `{"types": [{"name": "a", "section": "b\nc"}]}`: "over lines",
	} {
		if _, err := Parse([]byte(in)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", in, err)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if c, err := Load(dir); err != nil || c.Prefix != "v" {
		t.Error("defaults", err)
	}
	b, err := Default().Write()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, File), b, 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err := Load(dir); err != nil || len(c.Types) != 11 || c.Type("fix").Section != "Fixed" {
		t.Errorf("%+v %v", c, err)
	}
	if err := os.WriteFile(filepath.Join(dir, File), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), File) {
		t.Error(err)
	}
}

func TestWebAddress(t *testing.T) {
	for in, want := range map[string]string{
		"git@example.com:shop/tea.git": "https://example.com/shop/tea", "https://sam:hush@example.com/shop/tea.git": "https://example.com/shop/tea",
		"ssh://git@example.com:2222/shop/tea": "https://example.com/shop/tea", "http://example.com:8080/a/": "https://example.com:8080/a",
		"/srv/tea.git": "", "file:///srv/tea": "", `C:\work\tea`: "", "": "", "https://example.com": "", "javascript:alert(1)": "",
	} {
		if got := WebAddress(in); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}
