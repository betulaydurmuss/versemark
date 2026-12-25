// Package changelog writes releases as Markdown and puts them into a
// changelog that people keep by hand as well.
package changelog

import (
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

// Links makes the addresses of commits, issues and comparisons. The zero
// value makes none.
type Links struct {
	Base string
	dash string // GitLab keeps its pages below /-/
}

// LinksTo returns the links of a repository by its web address.
func LinksTo(web string) Links {
	l := Links{Base: strings.TrimSuffix(web, "/")}
	if host := strings.TrimPrefix(l.Base, "https://"); strings.HasPrefix(host, "gitlab.") {
		l.dash = "/-"
	}
	return l
}

func (l Links) to(text, path string) string {
	if l.Base == "" {
		return text
	}
	return "[" + text + "](" + l.Base + path + ")"
}

func (l Links) commit(c history.Change) string {
	return l.to(c.Hash.Short(), l.dash+"/commit/"+c.Hash.String())
}

func (l Links) issue(n string) string { return l.to("#"+n, l.dash+"/issues/"+n) }

// Section is a part of the notes of a release.
type Section struct {
	Title   string           `json:"title"`
	Entries []history.Change `json:"entries"`
}

// Breaking is the title of the section for changes that break something.
const Breaking = "Breaking changes"

// Sections sorts the changes of a release the way people read them: what
// breaks first, then the sections of the settings, scopes together.
func Sections(conf *config.Config, r *history.Release) []Section {
	var out []Section
	add := func(title string, pick func(history.Change) bool) {
		s := Section{Title: title}
		for _, c := range r.Changes {
			if c.Undone == "" && !c.Merge && pick(c) {
				s.Entries = append(s.Entries, c)
			}
		}
		slices.Reverse(s.Entries) // told in the order it happened
		slices.SortStableFunc(s.Entries, func(a, b history.Change) int { return strings.Compare(a.Message.Scope, b.Message.Scope) })
		if len(s.Entries) > 0 {
			out = append(out, s)
		}
	}
	add(Breaking, func(c history.Change) bool { return c.Message.Breaking })
	var done []string
	for _, t := range conf.Types {
		if t.Section == "" || slices.Contains(done, t.Section) {
			continue
		}
		done = append(done, t.Section)
		add(t.Section, func(c history.Change) bool {
			x := conf.Type(c.Message.Type)
			return x != nil && x.Section == t.Section && !c.Message.Breaking
		})
	}
	return out
}

// Title is the heading of a release.
func Title(l Links, r *history.Release) string {
	s := "[" + r.Version.String() + "]"
	switch {
	case l.Base == "":
		s = r.Version.String()
	case r.Previous != "":
		s += "(" + l.Base + l.dash + "/compare/" + r.Previous + "..." + r.Tag + ")"
	default:
		s += "(" + l.Base + l.dash + "/commits/" + r.Tag + ")"
	}
	return s + " - " + r.Date.Format(time.DateOnly)
}

// Notes writes the sections of a release without its heading.
func Notes(conf *config.Config, l Links, r *history.Release) string {
	var b strings.Builder
	for _, s := range Sections(conf, r) {
		b.WriteString("### " + s.Title + "\n\n")
		for _, c := range s.Entries {
			text := prose(l, c.Message.Description)
			if s.Title == Breaking && len(c.Message.Notes) > 0 {
				text = prose(l, strings.Join(c.Message.Notes, "\n"))
			}
			b.WriteString("- ")
			if c.Message.Scope != "" {
				b.WriteString("**" + prose(Links{}, c.Message.Scope) + ":** ")
			}
			b.WriteString(text + " (" + l.commit(c) + ")")
			var more []string
			for _, n := range c.Message.Refs {
				if !strings.Contains(text, "#"+n) {
					more = append(more, l.issue(n))
				}
			}
			if len(more) > 0 {
				b.WriteString(", see " + strings.Join(more, ", "))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return "Nothing that users would notice.\n"
	}
	return strings.TrimSuffix(b.String(), "\n")
}

var (
	code     = regexp.MustCompile("`[^`\n]+`")
	issueRef = regexp.MustCompile(`#(\d{1,9})\b`)
	space    = regexp.MustCompile(`\s+`)
	special  = strings.NewReplacer("<", "&lt;", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`)
)

// prose puts text from a commit on one line. What stands in backticks is
// kept, everything else cannot turn into markup.
func prose(l Links, s string) string {
	s = strings.TrimSpace(space.ReplaceAllString(s, " "))
	var b strings.Builder
	plain := func(t string) {
		t = special.Replace(t)
		if l.Base != "" {
			t = issueRef.ReplaceAllStringFunc(t, func(x string) string { return l.issue(x[1:]) })
		}
		b.WriteString(t)
	}
	at := 0
	for _, m := range code.FindAllStringIndex(s, -1) {
		plain(s[at:m[0]])
		b.WriteString(s[m[0]:m[1]])
		at = m[1]
	}
	plain(s[at:])
	return b.String()
}

const top = `# Changelog

All changes users would notice, newest first. Versions follow
[Semantic Versioning](https://semver.org).
`

// Write returns the changelog of releases, newest first.
func Write(conf *config.Config, l Links, rels []*history.Release) string {
	out, _ := Merge("", conf, l, rels)
	return out
}

func newer(a, b semver.Version) bool { return semver.Compare(a, b) > 0 }
