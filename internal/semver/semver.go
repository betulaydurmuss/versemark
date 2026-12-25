// Package semver reads, orders and raises version numbers as Semantic
// Versioning 2.0.0 defines them.
package semver

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Version is a version number.
type Version struct {
	Major, Minor, Patch uint64
	Pre                 []string
	Build               string
}

// Level is how much a change raises a version.
type Level int

// Levels, smallest first.
const (
	None Level = iota
	Patch
	Minor
	Major
)

var levelNames = []string{"none", "patch", "minor", "major"}

func (l Level) String() string { return levelNames[l] }

// MarshalText writes the name of a level.
func (l Level) MarshalText() ([]byte, error) { return []byte(l.String()), nil }

// UnmarshalText reads the name of a level.
func (l *Level) UnmarshalText(b []byte) error {
	i := slices.Index(levelNames, string(b))
	if i < 0 {
		return fmt.Errorf("%q is not none, patch, minor or major", b)
	}
	*l = Level(i)
	return nil
}

const number = `(0|[1-9]\d{0,17})`

var shape = regexp.MustCompile(`^` + number + `\.` + number + `\.` + number +
	`(?:-((?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*))*))?(?:\+([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)

// Parse reads a version without any prefix.
func Parse(s string) (Version, error) {
	m := shape.FindStringSubmatch(s)
	if m == nil {
		return Version{}, fmt.Errorf("%q is not a version such as 1.2.3", s)
	}
	var v Version
	v.Major, _ = strconv.ParseUint(m[1], 10, 64) // the pattern bounds the digits
	v.Minor, _ = strconv.ParseUint(m[2], 10, 64)
	v.Patch, _ = strconv.ParseUint(m[3], 10, 64)
	if m[4] != "" {
		v.Pre = strings.Split(m[4], ".")
	}
	v.Build = m[5]
	return v, nil
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if len(v.Pre) > 0 {
		s += "-" + strings.Join(v.Pre, ".")
	}
	if v.Build != "" {
		s += "+" + v.Build
	}
	return s
}

// MarshalText writes the version as text.
func (v Version) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

// Core is the version without pre-release and build.
func (v Version) Core() Version { return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch} }

// Compare orders versions; build metadata does not count.
func Compare(a, b Version) int {
	if n := cmp.Or(cmp.Compare(a.Major, b.Major), cmp.Compare(a.Minor, b.Minor), cmp.Compare(a.Patch, b.Patch)); n != 0 {
		return n
	}
	if len(a.Pre) == 0 || len(b.Pre) == 0 { // a release comes after its pre-releases
		return cmp.Compare(len(b.Pre), len(a.Pre))
	}
	return slices.CompareFunc(a.Pre, b.Pre, identifier)
}

func identifier(a, b string) int {
	an, bn := digits(a), digits(b)
	switch {
	case an && bn: // of any length, so not as numbers
		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
	case an:
		return -1
	case bn:
		return 1
	}
	return strings.Compare(a, b)
}

func digits(s string) bool { return strings.Trim(s, "0123456789") == "" }

// Raise returns the release that follows v. A pre-release counts as a step
// on the way to its core.
func (v Version) Raise(l Level) Version {
	switch l {
	case Major:
		return Version{Major: v.Major + 1}
	case Minor:
		return Version{Major: v.Major, Minor: v.Minor + 1}
	case Patch:
		return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}
	}
	return v
}

// Between tells which part was raised from a to b.
func Between(a, b Version) Level {
	switch {
	case Compare(a.Core(), b.Core()) >= 0:
		return None
	case a.Major != b.Major:
		return Major
	case a.Minor != b.Minor:
		return Minor
	}
	return Patch
}

// Channel names the pre-release channel and its counter: beta and 2 for
// 1.0.0-beta.2.
func (v Version) Channel() (string, uint64, bool) {
	if len(v.Pre) != 2 || !digits(v.Pre[1]) {
		return "", 0, false
	}
	n, err := strconv.ParseUint(v.Pre[1], 10, 64)
	return v.Pre[0], n, err == nil
}

var channel = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{0,30}$`)

// ValidChannel tells whether pre-releases can be named like that. The empty
// name stands for a normal release.
func ValidChannel(s string) bool { return s == "" || channel.MatchString(s) }
