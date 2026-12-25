package changelog

import (
	"regexp"
	"slices"
	"strings"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

var (
	heading    = regexp.MustCompile(`^## +\[?[vV]?(\d+\.\d+\.\d+[0-9A-Za-z.+-]*)`)
	unreleased = regexp.MustCompile(`(?i)^## +\[?unreleased\b`)
	linkLine   = regexp.MustCompile(`^\[[^\]]+\]: `)
)

// part is a stretch of a changelog: what stands above the first release, a
// release or the list of links at the end.
type part struct {
	kind    string // "", "release", "unreleased", "links"
	version semver.Version
	lines   []string
}

// cut divides a changelog at its headings. Lines inside code blocks are
// not taken for headings.
func cut(text string) []*part {
	ps := []*part{{}}
	fence := ""
	lines := strings.Split(text, "\n")
	tail := len(lines)
	for tail > 0 && (strings.TrimSpace(lines[tail-1]) == "" || linkLine.MatchString(lines[tail-1])) {
		tail--
	}
	for _, l := range lines[:tail] {
		mark := strings.TrimLeft(l, " ")
		switch {
		case fence != "":
			if strings.HasPrefix(mark, fence) {
				fence = ""
			}
		case strings.HasPrefix(mark, "```") || strings.HasPrefix(mark, "~~~"):
			fence = mark[:3]
		case unreleased.MatchString(l):
			ps = append(ps, &part{kind: "unreleased"})
		case heading.MatchString(l):
			if v, err := semver.Parse(heading.FindStringSubmatch(l)[1]); err == nil {
				ps = append(ps, &part{kind: "release", version: v})
			}
		}
		last := ps[len(ps)-1]
		last.lines = append(last.lines, l)
	}
	if tail < len(lines) {
		ps = append(ps, &part{kind: "links", lines: lines[tail:]})
	}
	return ps
}

// Merge adds the releases a changelog does not have yet and returns the
// tags it added. Everything that is there stays as it is. Notes somebody
// wrote under Unreleased move to the newest release.
func Merge(text string, conf *config.Config, l Links, rels []*history.Release) (string, []string) {
	dos := strings.Contains(text, "\r\n")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.TrimSpace(text) == "" {
		text = top
	}
	ps := cut(text)
	has := func(v semver.Version) bool {
		return slices.ContainsFunc(ps, func(p *part) bool { return p.kind == "release" && semver.Compare(p.version, v) == 0 })
	}
	added := []string{}
	for _, r := range slices.Backward(rels) {
		if has(r.Version) {
			continue
		}
		added = append(added, r.Tag)
		body := strings.TrimSpace(Notes(conf, l, r))
		at, newest := place(ps, r.Version)
		if newest && at > 0 && ps[at-1].kind == "unreleased" && r == rels[0] {
			if own := strings.TrimSpace(strings.Join(ps[at-1].lines[1:], "\n")); own != "" {
				body = own + "\n\n" + body
				ps[at-1].lines = ps[at-1].lines[:1]
			}
		}
		ps = slices.Insert(ps, at, &part{kind: "release", version: r.Version, lines: strings.Split("## "+Title(l, r)+"\n\n"+body, "\n")})
	}
	if len(added) == 0 {
		return back(text, dos), added
	}
	var out []string
	for _, p := range ps {
		if s := strings.Trim(strings.Join(p.lines, "\n"), "\n"); s != "" {
			out = append(out, s)
		}
	}
	return back(strings.Join(out, "\n\n")+"\n", dos), added
}

func back(s string, dos bool) string {
	if dos {
		return strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

// place finds where a version belongs, and whether it is the newest there.
func place(ps []*part, v semver.Version) (int, bool) {
	newest := true
	for i, p := range ps {
		if p.kind == "release" {
			if newer(v, p.version) {
				return i, newest
			}
			newest = false
		}
		if p.kind == "links" {
			return i, newest
		}
	}
	return len(ps), newest
}
