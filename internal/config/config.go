// Package config reads .versemark.json: which types of commits there are,
// how much each raises the version and where links go.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/betulaydurmuss/versemark/internal/semver"
)

// File is the name of the settings in the root of a repository.
const File = ".versemark.json"

// Type is a type of commit.
type Type struct {
	Name string `json:"name"`
	// Section is the heading in the changelog; commits of a type without
	// one are left out unless they break something.
	Section string       `json:"section,omitempty"`
	Bump    semver.Level `json:"bump"`
}

// Config are the settings of a repository.
type Config struct {
	// Prefix stands before the version in tags. Other tags are not looked at.
	Prefix string `json:"prefix"`
	// First is the version of the first release.
	First string `json:"first"`
	// ZeroMajor is what a breaking change raises before 1.0.0.
	ZeroMajor semver.Level `json:"zeroMajor"`
	Types     []Type       `json:"types"`
	// Scopes are the scopes there are; empty allows any.
	Scopes []string `json:"scopes,omitempty"`
	// MaxHeader is the longest first line that is fine.
	MaxHeader int `json:"maxHeader"`
	// Repository is the address links in the changelog go to. Without one
	// it is worked out from the remote called origin.
	Repository string `json:"repository,omitempty"`
	Changelog  string `json:"changelog"`
}

// Default returns the settings that hold without a file.
func Default() *Config {
	return &Config{
		Prefix: "v", First: "0.1.0", ZeroMajor: semver.Minor, MaxHeader: 72, Changelog: "CHANGELOG.md",
		Types: []Type{
			{"feat", "Added", semver.Minor}, {"fix", "Fixed", semver.Patch}, {"perf", "Faster", semver.Patch}, {"revert", "Taken back", semver.Patch},
			{"docs", "", semver.None}, {"style", "", semver.None}, {"refactor", "", semver.None}, {"test", "", semver.None},
			{"build", "", semver.None}, {"ci", "", semver.None}, {"chore", "", semver.None},
		},
	}
}

// Load reads the settings of a folder, or the defaults if it has none.
func Load(dir string) (*Config, error) {
	b, err := os.ReadFile(filepath.Join(dir, File)) //nolint:gosec // the folder the user named
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, err
	}
	c, err := Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	return c, nil
}

var typeName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,30}$`)

// Parse reads settings; what they leave out keeps its default.
func Parse(b []byte) (*Config, error) {
	c := Default()
	types := c.Types
	c.Types = nil
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(c); err != nil {
		var syn *json.SyntaxError
		if errors.As(err, &syn) {
			return nil, fmt.Errorf("line %d: %w", 1+bytes.Count(b[:min(int(syn.Offset), len(b))], []byte("\n")), err)
		}
		return nil, errors.New(strings.TrimPrefix(err.Error(), "json: "))
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("something follows after the end")
	}
	if c.Types == nil {
		c.Types = types
	}
	return c, c.check()
}

func (c *Config) check() error {
	if _, err := semver.Parse(c.First); err != nil {
		return fmt.Errorf("first: %w", err)
	}
	if c.ZeroMajor == semver.None {
		return errors.New("zeroMajor: a breaking change has to raise something")
	}
	if c.MaxHeader < 20 {
		return errors.New("maxHeader: use at least 20")
	}
	if c.Changelog == "" || filepath.Base(c.Changelog) != c.Changelog {
		return errors.New("changelog: write the name of a file, without a folder")
	}
	if c.Repository != "" && WebAddress(c.Repository) == "" {
		return fmt.Errorf("repository: %q is not an address links can go to", c.Repository)
	}
	seen := map[string]bool{}
	for _, t := range c.Types {
		if !typeName.MatchString(t.Name) || seen[t.Name] {
			return fmt.Errorf("types: %q is not a name in small letters, or there twice", t.Name)
		}
		if strings.ContainsAny(t.Section, "\r\n") {
			return fmt.Errorf("types: the section of %s goes over lines", t.Name)
		}
		seen[t.Name] = true
	}
	return nil
}

// Type finds a type by name, nil if there is none.
func (c *Config) Type(name string) *Type {
	for i := range c.Types {
		if c.Types[i].Name == name {
			return &c.Types[i]
		}
	}
	return nil
}

// Version reads the version a tag names.
func (c *Config) Version(tag string) (semver.Version, bool) {
	s, ok := strings.CutPrefix(tag, c.Prefix)
	if !ok {
		return semver.Version{}, false
	}
	v, err := semver.Parse(s)
	return v, err == nil
}

// Write returns the settings as a file.
func (c *Config) Write() ([]byte, error) {
	b, err := json.MarshalIndent(c, "", "  ")
	return append(b, '\n'), err
}

var short = regexp.MustCompile(`^(?:[A-Za-z0-9_.-]+@)?([A-Za-z0-9.-]+\.[A-Za-z]+):([^/].*)$`)

// WebAddress turns the address of a remote into one for a browser. Names
// and passwords in it are dropped; anything but a server on the net gives
// an empty text.
func WebAddress(remote string) string {
	if m := short.FindStringSubmatch(remote); m != nil {
		remote = "https://" + m[1] + "/" + m[2]
	}
	u, err := url.Parse(remote)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	host := u.Host
	switch u.Scheme {
	case "http", "https":
	case "ssh", "git":
		host = u.Hostname() // the port is not that of the pages
	default:
		return ""
	}
	path := strings.TrimSuffix(strings.TrimSuffix(u.EscapedPath(), "/"), ".git")
	if path == "" {
		return ""
	}
	return "https://" + host + path
}
