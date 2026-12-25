package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/lint"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

func TestViews(t *testing.T) {
	rels := []*history.Release{{Tag: "v1.0.1", Verdict: history.TooSmall, Expected: "v1.1.0", Level: semver.Minor, Changes: make([]history.Change, 1)}, {Tag: "v1.0.0"}}
	cs := []Checked{{"abc", "Fixed it.", lint.Check(config.Default(), "Fixed the lid.")}, {"def", "fix: a b", lint.Check(config.Default(), "fix: a b")}}
	for name, x := range map[string]struct {
		write func(w *strings.Builder, format string) error
		want  []string
	}{
		"next": {func(w *strings.Builder, f string) error {
			return Next(w, f, history.Next{From: "v1.0.0", Why: "nothing", Taken: true})
		}, []string{"no release needed", "another branch"}},
		"releases": {func(w *strings.Builder, f string) error { return Releases(w, f, rels) }, []string{"too small, v1.1.0 would fit", "1 commit "}},
		"checks":   {func(w *strings.Builder, f string) error { return Checks(w, f, cs) }, []string{"2 messages, 1 with remarks: 1 bad", "Fixed it.", "fix: the lid"}},
		"rules":    {func(w *strings.Builder, f string) error { return Rules(w, f) }, []string{"breaking-lost"}},
	} {
		for _, f := range []string{Table, Markdown} {
			var b strings.Builder
			if err := x.write(&b, f); err != nil {
				t.Error(err)
			}
			for _, w := range x.want {
				if !strings.Contains(b.String(), w) {
					t.Errorf("%s as %s: no %q in\n%s", name, f, w, b.String())
				}
			}
		}
		var b strings.Builder
		if err := x.write(&b, JSON); err != nil || !json.Valid([]byte(b.String())) {
			t.Errorf("%s: %v %s", name, err, b.String())
		}
	}
}
