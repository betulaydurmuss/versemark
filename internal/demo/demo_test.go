package demo

import (
	"testing"

	"github.com/betulaydurmuss/versemark/internal/project"
)

func TestStory(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir); err != nil {
		t.Fatal(err)
	}
	s, err := project.Read(dir, 1000)
	if err != nil {
		t.Fatal(err)
	}
	h := s.History
	if len(h.Releases) != 9 || h.Next.Tag != "v2.0.0" || h.Next.From != "v1.2.1" {
		t.Errorf("%d releases, next %+v", len(h.Releases), h.Next)
	}
	for _, r := range h.Releases {
		want := map[string]string{"v0.1.0": "", "v1.1.1": "too small", "v1.0.0": "fits"}
		if w, ok := want[r.Tag]; ok && r.Verdict != w {
			t.Errorf("%s: %s", r.Tag, r.Verdict)
		}
	}
	if s.Web != "https://git.example.com/teahouse/kettle" || Write(dir) == nil {
		t.Error(s.Web)
	}
}
