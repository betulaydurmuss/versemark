package lint

import (
	"slices"
	"strings"
	"testing"

	"github.com/betulaydurmuss/versemark/internal/config"
)

func conf() *config.Config {
	c := config.Default()
	c.Scopes = []string{"kitchen", "menu"}
	return c
}

// Every rule comes with a message it finds and one it does not.
func TestRules(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Rules {
		if seen[r.Code] || r.Title == "" || r.Why == "" || !slices.Contains([]string{Bad, Warn, Info}, r.Level) {
			t.Errorf("%+v", r)
		}
		seen[r.Code] = true
		if got := Check(conf(), r.Bad); len(got.Problems) != 1 || got.Problems[0].Code != r.Code {
			t.Errorf("%s: %q gives %+v", r.Code, r.Bad, got.Problems)
		}
		if got := Check(conf(), r.Good); len(got.Problems) != 0 || got.Suggestion != "" {
			t.Errorf("%s: %q gives %+v", r.Code, r.Good, got)
		}
	}
}

func TestSuggestions(t *testing.T) {
	for in, want := range map[string]string{
		"Added oolong tea.":            "feat: add oolong tea",
		"Fixed the lid":                "fix: the lid",
		"feature(menu)!:Added Oolong.": "feat(menu)!: add Oolong",
		"[docs] Explain the menu":      "docs: explain the menu",
		"FIX: Closed the lid":          "fix: close the lid",
		"banana: x y":                  "",
		"Something else":               "",
		"fix: stuff":                   "",
		"fix(): close the lid":         "fix: close the lid",
		"Merge branch 'main' into tea": "",
		"Revert \"feat: x\"\n\nThis reverts commit 676104e1.": "",
		"feat: API for menus": "",
		"":                    "",
	} {
		got := Check(conf(), in)
		if got.Suggestion != want {
			t.Errorf("%q: %q, want %q", in, got.Suggestion, want)
		}
		if want != "" {
			if again := Check(conf(), want); slices.ContainsFunc(again.Problems, func(p Problem) bool { return p.Code != "breaking-silent" }) {
				t.Errorf("%q does not pass itself: %+v", want, again.Problems)
			}
		}
	}
}

func TestPlaces(t *testing.T) {
	r := Check(conf(), "fix(menü): Closed ş.\nx\n\nbreaking changes: y")
	var got []string
	for _, p := range r.Problems {
		got = append(got, p.Code+string(rune('0'+p.Line)))
		line := []rune(strings.Split("fix(menü): Closed ş.\nx\n\nbreaking changes: y", "\n")[p.Line-1])
		if p.Code == "full-stop" && string(line[p.From-1:p.To-1]) != "." || p.Code == "unknown-scope" && string(line[p.From-1:p.To-1]) != "menü" ||
			p.Code == "capital" && line[p.From-1] != 'C' {
			t.Errorf("%+v", p)
		}
	}
	if s := strings.Join(got, " "); s != "unknown-scope1 capital1 past-tense1 full-stop1 no-blank-line2 breaking-lost4" || !r.Bad() {
		t.Errorf("%s", s)
	}
	if r := Check(conf(), "fix: close the lid."); r.Bad() {
		t.Error("a full stop is not bad")
	}
}

func FuzzCheck(f *testing.F) {
	for _, r := range Rules {
		f.Add(r.Bad)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, p := range Check(conf(), s).Problems {
			if p.Line < 1 || p.From < 1 || p.To <= p.From {
				t.Errorf("%q: %+v", s, p)
			}
		}
	})
}
