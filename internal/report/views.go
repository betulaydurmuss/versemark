package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/lint"
)

// Next explains the version to come.
func Next(w io.Writer, format string, n history.Next) error {
	if format == JSON {
		return writeJSON(w, n)
	}
	var b strings.Builder
	rows := [][]string{{"next", n.Tag}, {"after", n.From}, {"raises", n.Level.String()}, {"because", n.Why}}
	if n.Tag == "" {
		rows[0][1] = "no release needed"
	}
	if n.Taken {
		rows = append(rows, []string{"but", "the tag exists on another branch"})
	}
	table(&b, format, []string{"what", "value"}, rows)
	return finish(w, &b)
}

// Releases lists releases and what is wrong with their numbers.
func Releases(w io.Writer, format string, rels []*history.Release) error {
	if format == JSON {
		type line struct {
			Tag      string    `json:"tag"`
			Date     time.Time `json:"date"`
			Changes  int       `json:"changes"`
			Level    string    `json:"level"`
			Verdict  string    `json:"verdict,omitempty"`
			Expected string    `json:"expected,omitempty"`
		}
		out := []line{}
		for _, r := range rels {
			out = append(out, line{r.Tag, r.Date, len(r.Changes), r.Level.String(), r.Verdict, r.Expected})
		}
		return writeJSON(w, out)
	}
	var b strings.Builder
	var rows [][]string
	for _, r := range rels {
		verdict := r.Verdict
		if verdict != "" && verdict != history.Fits {
			verdict += ", " + r.Expected + " would fit"
		}
		rows = append(rows, []string{r.Tag, r.Date.Format(time.DateOnly), plural(len(r.Changes), "commit"), r.Level.String(), verdict})
	}
	table(&b, format, []string{"release", "date", "holds", "asks for", "number"}, rows)
	return finish(w, &b)
}

// Checked is a message that was looked at.
type Checked struct {
	Name   string       `json:"name"` // the hash or the file
	Header string       `json:"header"`
	Result *lint.Result `json:"result"`
}

// Checks tells what is wrong with messages.
func Checks(w io.Writer, format string, cs []Checked) error {
	if format == JSON {
		return writeJSON(w, cs)
	}
	var b strings.Builder
	n, wrong := map[string]int{}, 0
	for _, c := range cs {
		if len(c.Result.Problems) > 0 {
			wrong++
		}
		for _, p := range c.Result.Problems {
			n[p.Level]++
		}
	}
	heading(&b, format, 1, fmt.Sprintf("%s, %d with remarks: %d bad, %d warnings, %d notes", plural(len(cs), "message"), wrong, n[lint.Bad], n[lint.Warn], n[lint.Info]))
	for _, c := range cs {
		if len(c.Result.Problems) == 0 {
			continue
		}
		heading(&b, format, 2, c.Name+" "+c.Header)
		for _, p := range c.Result.Problems {
			if format == Markdown {
				fmt.Fprintf(&b, "- **%s** %s: %s\n", p.Level, md(p.Title), md(p.Message))
				continue
			}
			fmt.Fprintf(&b, "  %-4s  %d:%d  %s (%s)\n", p.Level, p.Line, p.From, plain(p.Message), p.Code)
		}
		if s := c.Result.Suggestion; s != "" {
			if format == Markdown {
				fmt.Fprintf(&b, "- better: %s\n", md(s))
			} else {
				fmt.Fprintf(&b, "  try   %s\n", plain(s))
			}
		}
	}
	return finish(w, &b)
}

// Rules lists the rules for messages.
func Rules(w io.Writer, format string) error {
	if format == JSON {
		return writeJSON(w, lint.Rules)
	}
	var b strings.Builder
	var rows [][]string
	for _, r := range lint.Rules {
		rows = append(rows, []string{r.Code, r.Level, r.Title, r.Why})
	}
	table(&b, format, []string{"rule", "level", "what", "why"}, rows)
	return finish(w, &b)
}
