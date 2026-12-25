package report

import (
	"io"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/history"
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
