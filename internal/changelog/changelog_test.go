package changelog

import (
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/message"
	"github.com/betulaydurmuss/versemark/internal/repo"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

var day = time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

func release(version, previous string, texts ...string) *history.Release {
	v, err := semver.Parse(version)
	if err != nil {
		panic(err)
	}
	r := &history.Release{Tag: "v" + version, Version: v, Previous: previous, Date: day}
	for i, t := range texts {
		r.Changes = append(r.Changes, history.Change{Hash: repo.Hash{byte(i + 1)}, Text: t, Message: message.Parse(t)})
	}
	return r
}

func TestNotes(t *testing.T) {
	r := release("1.1.0", "v1.0.0", "fix(menu): keep <b> and `a_b` as *is* (#12)", "docs: nothing", "feat: second", "feat(bar)!: x\n\nBREAKING CHANGE: use\ngrams\n\nCloses #3",
		"feat(bar): in a scope", "feat: first", "Merge it")
	r.Changes[2].Undone = "x"
	got := "## " + Title(LinksTo("https://example.com/shop/tea"), r) + "\n\n" + Notes(config.Default(), Links{}, r)
	want := "## [1.1.0](https://example.com/shop/tea/compare/v1.0.0...v1.1.0) - 2026-04-02\n\n" +
		"### Breaking changes\n\n- **bar:** use grams (0400000), see #3\n\n### Added\n\n- first (0600000)\n- **bar:** in a scope (0500000)\n\n" +
		"### Fixed\n\n- **menu:** keep &lt;b> and `a_b` as \\*is\\* (#12) (0100000)\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	linked := Notes(config.Default(), LinksTo("https://gitlab.example.com/a/b"), r)
	for _, w := range []string{"([#12](https://gitlab.example.com/a/b/-/issues/12))", "/-/commit/0100000000", "see [#3]("} {
		if !strings.Contains(linked, w) {
			t.Errorf("no %q in %s", w, linked)
		}
	}
	if s := Notes(config.Default(), Links{}, release("1.0.0", "", "docs: a")); !strings.HasPrefix(s, "Nothing") {
		t.Error(s)
	}
	if s := Title(LinksTo("https://example.com/a/b"), release("1.0.0", "")); !strings.Contains(s, "/commits/v1.0.0") {
		t.Error(s)
	}
}
