package message

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]Message{
		"feat: add tea":                {Type: "feat", Description: "add tea"},
		"Fix(menu)!:  drop soup (#12)": {Type: "fix", Scope: "menu", Breaking: true, Description: "drop soup (#12)", Refs: []string{"12"}},
		"Update things":                {Description: "Update things"},
		"feat:no space":                {Description: "feat:no space"},
		"feat(): x":                    {Description: "feat(): x"},
		"fix: a\n\nWhy it was so.\nAnd more.\n\nRefs: #4, #5\nReviewed-by: Sam Example": {Type: "fix", Description: "a", Body: "Why it was so.\nAnd more.",
			Footers: []Footer{{"Refs", "#4, #5"}, {"Reviewed-by", "Sam Example"}}, Refs: []string{"4", "5"}},
		"feat: b\n\nBREAKING CHANGE: the port moved\nto 8080\n\nand the path too\n\nCloses #9": {Type: "feat", Description: "b", Breaking: true,
			Notes:   []string{"the port moved\nto 8080\n\nand the path too"},
			Footers: []Footer{{"BREAKING CHANGE", "the port moved\nto 8080\n\nand the path too"}, {"Closes", "#9"}}, Refs: []string{"9"}},
		"feat: c\n\nNote: this is a paragraph\n\nplain end": {Type: "feat", Description: "c", Body: "Note: this is a paragraph\n\nplain end"},
		"Revert \"feat: add tea\"\n\nThis reverts commit 0123456789abcdef0123456789abcdef01234567.": {Type: "revert", Description: "feat: add tea",
			Body: "This reverts commit 0123456789abcdef0123456789abcdef01234567.", Reverts: []string{"0123456789abcdef0123456789abcdef01234567"}},
		"revert: tea\n\nRefs: 676104e, a215868": {Type: "revert", Description: "tea", Footers: []Footer{{"Refs", "676104e, a215868"}}, Reverts: []string{"676104e", "a215868"}},
		"":                                      {},
	} {
		want.Header, _, _ = strings.Cut(in, "\n")
		if got := Parse(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q\n got %+v\nwant %+v", in, got, want)
		}
		if got := Parse(strings.ReplaceAll(in, "\n", "\r\n") + "\r\n"); !reflect.DeepEqual(got, want) {
			t.Errorf("%q with other line ends: %+v", in, got)
		}
	}
}

func TestClean(t *testing.T) {
	in := "\nfix: a\n\nbody\n# Please enter the message\n#\n# ------------------------ >8 ------------------------\ndiff --git"
	if got := Clean(in); got != "fix: a\n\nbody" {
		t.Errorf("%q", got)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"feat(a)!: b\n\nc\n\nD: e", "BREAKING CHANGE: x", "a\n\n\n\nRefs #1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		m := Parse(s)
		if m.Type != "" && m.Type != strings.ToLower(m.Type) || strings.Contains(m.Header, "\n") {
			t.Errorf("%q: %+v", s, m)
		}
	})
}
