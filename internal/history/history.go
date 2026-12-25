// Package history divides the commits of a repository among its releases,
// works out the version that comes next and tells which releases carry a
// number that does not fit their changes.
package history

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/message"
	"github.com/betulaydurmuss/versemark/internal/repo"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

// Change is a commit and what it means for a release.
type Change struct {
	Hash    repo.Hash       `json:"hash"`
	Author  string          `json:"author"`
	Date    time.Time       `json:"date"`
	Text    string          `json:"text"`
	Message message.Message `json:"message"`
	Merge   bool            `json:"merge,omitempty"`
	Level   semver.Level    `json:"level"`
	// Undone names the commit that took this one back within the same
	// release, or for a revert the one it took back. Neither counts.
	Undone string `json:"undone,omitempty"`
}

// Verdicts on the number of a release.
const (
	Fits     = "fits"
	TooSmall = "too small"
	TooLarge = "too large"
	Gap      = "gap" // numbers were skipped
)

// Release is a version with its changes, newest first.
type Release struct {
	Tag     string         `json:"tag"`
	Version semver.Version `json:"version"`
	// Previous is the tag the changes are counted from.
	Previous string       `json:"previous,omitempty"`
	Date     time.Time    `json:"date"`
	Changes  []Change     `json:"changes"`
	Level    semver.Level `json:"level"`
	// Verdict is empty for the first release and for pre-releases.
	Verdict string `json:"verdict,omitempty"`
	// Expected is the version the changes ask for.
	Expected string `json:"expected,omitempty"`
}

// Next is the release to come.
type Next struct {
	From  string       `json:"from,omitempty"` // the last release, as a tag
	Level semver.Level `json:"level"`
	// Tag is empty when nothing asks for a release.
	Tag     string         `json:"tag,omitempty"`
	Version semver.Version `json:"version"`
	// Taken is set when the tag exists on another branch already.
	Taken bool   `json:"taken,omitempty"`
	Why   string `json:"why"`
}

// History is a repository seen as releases.
type History struct {
	// Releases go from the newest to the oldest.
	Releases   []*Release `json:"releases"`
	Unreleased []Change   `json:"unreleased"`
	Next       Next       `json:"next"`
}

type builder struct {
	conf  *config.Config
	log   []*repo.Commit
	at    map[repo.Hash]int
	owner []int
}

// Build makes the history of a log, newest first, and the tags. channel
// asks for a pre-release such as beta, and is empty for a normal one.
func Build(conf *config.Config, log []*repo.Commit, tags []repo.Tag, channel string) *History {
	b := &builder{conf: conf, log: log, at: map[repo.Hash]int{}, owner: make([]int, len(log))}
	for i, c := range log {
		b.at[c.Hash] = i
		b.owner[i] = -1
	}
	rels := b.releases(tags)
	for i, r := range rels {
		b.claim(b.at[b.commitOf(tags, r.Tag)], i)
	}
	h := &History{Releases: rels, Unreleased: []Change{}}
	for i, c := range log {
		x := b.change(c)
		if o := b.owner[i]; o >= 0 {
			rels[o].Changes = append(rels[o].Changes, x)
		} else {
			h.Unreleased = append(h.Unreleased, x)
		}
	}
	undo(h.Unreleased)
	for i, r := range rels {
		undo(r.Changes)
		r.Level = b.level(r.Changes)
		b.judge(rels, i)
	}
	h.Next = b.next(rels, h.Unreleased, tags, channel)
	slices.Reverse(rels)
	return h
}

func (b *builder) commitOf(tags []repo.Tag, name string) repo.Hash {
	i := slices.IndexFunc(tags, func(t repo.Tag) bool { return t.Name == name })
	return tags[i].Commit
}

// releases finds the tags that count, lowest version first. Pre-releases
// whose release is out are part of it.
func (b *builder) releases(tags []repo.Tag) []*Release {
	var out []*Release
	byCommit := map[repo.Hash]int{}
	for _, t := range tags {
		v, ok := b.conf.Version(t.Name)
		i, here := b.at[t.Commit]
		if !ok || !here {
			continue
		}
		r := &Release{Tag: t.Name, Version: v, Date: t.Date, Changes: []Change{}}
		if r.Date.IsZero() {
			r.Date = b.log[i].Date
		}
		if j, twice := byCommit[t.Commit]; twice { // the higher of two tags on one commit
			if semver.Compare(out[j].Version, v) < 0 {
				out[j] = r
			}
			continue
		}
		byCommit[t.Commit] = len(out)
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *Release) int { return semver.Compare(a.Version, b.Version) })
	return slices.DeleteFunc(out, func(r *Release) bool {
		return len(r.Version.Pre) > 0 && slices.ContainsFunc(out, func(o *Release) bool {
			return len(o.Version.Pre) == 0 && semver.Compare(o.Version, r.Version.Core()) == 0
		})
	})
}

// claim gives a release every commit below its tag that no lower version
// has.
func (b *builder) claim(from, release int) {
	todo := []int{from}
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if b.owner[i] >= 0 {
			continue
		}
		b.owner[i] = release
		for _, p := range b.log[i].Parents {
			if j, ok := b.at[p]; ok {
				todo = append(todo, j)
			}
		}
	}
}

func (b *builder) change(c *repo.Commit) Change {
	x := Change{Hash: c.Hash, Author: c.Author, Date: c.Date, Text: c.Message, Message: message.Parse(c.Message), Merge: len(c.Parents) > 1}
	switch t := b.conf.Type(x.Message.Type); {
	case x.Message.Breaking:
		x.Level = semver.Major
	case t != nil && !x.Merge:
		x.Level = t.Bump
	}
	return x
}

// undo pairs reverts with what they take back, from the newest on: a
// revert that was itself taken back takes nothing back.
func undo(cs []Change) {
	for i := range cs {
		r := &cs[i]
		if r.Undone != "" {
			continue
		}
		for _, h := range r.Message.Reverts {
			for j := i + 1; j < len(cs); j++ {
				if cs[j].Undone == "" && strings.HasPrefix(cs[j].Hash.String(), h) {
					cs[j].Undone, r.Undone = r.Hash.Short(), cs[j].Hash.Short()
					cs[j].Level, r.Level = semver.None, semver.None
				}
			}
		}
	}
}

func (b *builder) level(cs []Change) semver.Level {
	l := semver.None
	for _, c := range cs {
		l = max(l, c.Level)
	}
	return l
}

// raise applies a level to a version; before 1.0.0 breaking is cheaper.
func (b *builder) raise(v semver.Version, l semver.Level) semver.Version {
	if v.Major == 0 && l == semver.Major {
		l = b.conf.ZeroMajor
	}
	return v.Raise(l)
}

func stable(r *Release) bool { return len(r.Version.Pre) == 0 }

func (b *builder) judge(rels []*Release, i int) {
	r := rels[i]
	if i > 0 {
		r.Previous = rels[i-1].Tag
	}
	if !stable(r) {
		return
	}
	j := i - 1
	level := r.Level
	for j >= 0 && !stable(rels[j]) {
		j--
	}
	if j < 0 {
		return
	}
	last := rels[j].Version
	want := b.raise(last, level)
	r.Expected = b.conf.Prefix + want.String()
	took := semver.Between(last, r.Version)
	switch {
	case took < semver.Between(last, want):
		r.Verdict = TooSmall
	case last.Major == 0 && semver.Compare(r.Version, semver.Version{Major: 1}) == 0:
		r.Verdict = Fits // leaving 0.x is a decision, not a change
	case took > semver.Between(last, want) && level != semver.None:
		r.Verdict = TooLarge
	case semver.Compare(r.Version, last.Raise(took)) != 0:
		r.Verdict = Gap
	default:
		r.Verdict = Fits
	}
}

func (b *builder) next(rels []*Release, fresh []Change, tags []repo.Tag, channel string) Next {
	n := Next{Level: b.level(fresh)}
	var base *Release
	var pre []*Release // since the last stable one
	level := n.Level
	for _, r := range rels {
		if stable(r) {
			base, pre, level = r, nil, n.Level
		} else {
			pre = append(pre, r)
			level = max(level, r.Level)
		}
	}
	if len(rels) > 0 {
		n.From = rels[len(rels)-1].Tag
	}
	first, _ := semver.Parse(b.conf.First) // checked when it was read
	switch {
	case len(fresh) == 0 && len(rels) == 0:
		n.Why = "there are no commits yet"
		return n
	case n.Level == semver.None && len(rels) > 0 && (channel != "" || len(pre) == 0):
		n.Why = "nothing since " + n.From + " that users would notice"
		return n
	case base == nil && len(pre) == 0:
		n.Version, n.Why = first, "it is the first release"
	case base == nil:
		n.Version = pre[len(pre)-1].Version.Core()
		n.Why = "it follows " + n.From
	default:
		n.Version = b.raise(base.Version, level)
		n.Why = b.why(base, level, rels, fresh)
	}
	for _, r := range pre { // never below what was announced
		if core := r.Version.Core(); semver.Compare(core, n.Version) > 0 {
			n.Version, n.Why = core, "it was announced by "+r.Tag
		}
	}
	if channel != "" {
		at := uint64(1)
		for _, t := range tags {
			if v, ok := b.conf.Version(t.Name); ok && semver.Compare(v.Core(), n.Version) == 0 {
				if c, i, ok := v.Channel(); ok && c == channel && i >= at {
					at = i + 1
				}
			}
		}
		n.Version.Pre = []string{channel, strconv.FormatUint(at, 10)}
	}
	n.Tag = b.conf.Prefix + n.Version.String()
	n.Taken = slices.ContainsFunc(tags, func(t repo.Tag) bool { return t.Name == n.Tag })
	return n
}

// why names the first commit that asks for the level.
func (b *builder) why(base *Release, level semver.Level, rels []*Release, fresh []Change) string {
	all := slices.Clone(fresh)
	for _, r := range rels {
		if !stable(r) && semver.Compare(r.Version, base.Version) > 0 {
			all = append(all, r.Changes...)
		}
	}
	count, last := 0, Change{}
	for _, c := range all {
		if c.Level == level {
			count++
			last = c
		}
	}
	what := map[semver.Level]string{semver.Major: "breaks something", semver.Minor: "adds something", semver.Patch: "mends something"}[level]
	s := fmt.Sprintf("%s %s", last.Hash.Short(), what)
	if count > 1 {
		s = fmt.Sprintf("%d commits %s, the first is %s", count, strings.Replace(strings.Replace(strings.Replace(what, "breaks", "break", 1), "adds", "add", 1), "mends", "mend", 1), last.Hash.Short())
	}
	if base.Version.Major == 0 && level == semver.Major && b.conf.ZeroMajor != semver.Major {
		s += "; before 1.0.0 that raises the " + b.conf.ZeroMajor.String() + " number"
	}
	return s
}

// Find returns a release by tag or version, nil if there is none.
func (h *History) Find(name string) *Release {
	for _, r := range h.Releases {
		if r.Tag == name || r.Version.String() == name {
			return r
		}
	}
	return nil
}

// Upcoming is the next release as if it were out, nil if there is none.
func (h *History) Upcoming(date time.Time) *Release {
	if h.Next.Tag == "" {
		return nil
	}
	return &Release{Tag: h.Next.Tag, Version: h.Next.Version, Previous: h.Next.From, Date: date, Changes: h.Unreleased, Level: h.Next.Level}
}
