package history

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/repo"
)

// tell builds a history of a straight line of commits. An entry that
// starts with a dash is a tag on the commit before it.
func tell(t *testing.T, conf *config.Config, channel string, entries ...string) *History {
	t.Helper()
	var log []*repo.Commit
	var tags []repo.Tag
	for _, e := range entries {
		if name, ok := strings.CutPrefix(e, "-"); ok {
			tags = append(tags, repo.Tag{Name: name, Commit: log[0].Hash})
			continue
		}
		n := len(log) + 1
		c := &repo.Commit{Hash: repo.Hash{byte(n), 0xff}, Date: time.Unix(int64(n)*3600, 0), Message: e}
		if len(log) > 0 {
			c.Parents = []repo.Hash{log[0].Hash}
		}
		log = append([]*repo.Commit{c}, log...)
	}
	return Build(conf, log, tags, channel)
}

func undoing(n int) string {
	return fmt.Sprintf("revert: it\n\nRefs: %s", repo.Hash{byte(n), 0xff}.Short())
}

func TestNext(t *testing.T) {
	for _, x := range []struct {
		name, channel, want, why string
		entries                  []string
	}{
		{"empty", "", "", "no commits", nil},
		{"first", "", "v0.1.0", "first release", []string{"chore: start"}},
		{"patch", "", "v1.0.1", "02ff000 mends", []string{"feat: a", "-v1.0.0", "fix: b"}},
		{"minor", "", "v1.1.0", "adds", []string{"feat: a", "-v1.0.0", "fix: b", "feat: c", "docs: d"}},
		{"major", "", "v2.0.0", "2 commits break", []string{"feat: a", "-v1.0.0", "fix!: b", "docs: c\n\nBREAKING CHANGE: d"}},
		{"before 1.0.0", "", "v0.3.0", "minor number", []string{"feat: a", "-v0.2.5", "fix!: b"}},
		{"nothing", "", "", "nothing since v1.0.0", []string{"feat: a", "-v1.0.0", "docs: b", "Fix it"}},
		{"taken back", "", "", "nothing since", []string{"feat: a", "-v1.0.0", "feat: b", undoing(2)}},
		{"taken back twice", "", "v1.1.0", "adds", []string{"feat: a", "-v1.0.0", "feat: b", undoing(2), undoing(3)}},
		{"taken back later", "", "v1.0.1", "mends", []string{"feat: a", "-v1.0.0", undoing(1)}},
		{"other tags", "", "v1.0.1", "", []string{"feat: a", "-v1.0.0", "-nightly", "fix: b", "-1.5.0", "-v2"}},
		{"channel", "beta", "v1.1.0-beta.1", "", []string{"feat: a", "-v1.0.0", "feat: b"}},
		{"channel again", "beta", "v1.1.0-beta.3", "", []string{"feat: a", "-v1.0.0", "feat: b", "-v1.1.0-beta.1", "fix: c", "-v1.1.0-beta.2", "fix: d"}},
		{"channel grows", "beta", "v2.0.0-beta.1", "", []string{"feat: a", "-v1.0.0", "feat: b", "-v1.1.0-beta.1", "fix!: c"}},
		{"channel idle", "beta", "", "nothing since v1.1.0-beta.1", []string{"feat: a", "-v1.0.0", "feat: b", "-v1.1.0-beta.1", "docs: c"}},
		{"out of beta", "", "v1.1.0", "", []string{"feat: a", "-v1.0.0", "feat: b", "-v1.1.0-beta.1"}},
		{"announced", "", "v2.0.0", "announced by v2.0.0-rc.1", []string{"feat: a", "-v1.0.0", "feat: b", "-v2.0.0-rc.1", "fix: c"}},
		{"only a beta", "", "v1.0.0", "follows", []string{"feat: a", "-v1.0.0-beta.1", "fix: b"}},
	} {
		h := tell(t, config.Default(), x.channel, x.entries...)
		if h.Next.Tag != x.want || !strings.Contains(h.Next.Why, x.why) {
			t.Errorf("%s: %q because %s; want %q", x.name, h.Next.Tag, h.Next.Why, x.want)
		}
		if up := h.Upcoming(time.Now()); (up == nil) != (x.want == "") {
			t.Errorf("%s: upcoming %+v", x.name, up)
		}
	}
}

func TestReleases(t *testing.T) {
	h := tell(t, config.Default(), "", "feat: a", "-v0.9.0", "feat!: b", "-v1.0.0", "feat: c", "-v1.0.1", "fix: d", "-v1.1.0-rc.1", "feat: e", "-v1.1.0",
		"fix: f", "-v1.2.0", "fix: g", "-v1.2.4", "chore: h", "-v1.2.5", "-v1.2.6")
	var got []string
	for _, r := range h.Releases {
		got = append(got, fmt.Sprintf("%s %d %s", r.Tag, len(r.Changes), r.Verdict))
	}
	want := "v1.2.6 1 gap, v1.2.4 1 gap, v1.2.0 1 too large, v1.1.0 2 fits, v1.0.1 1 too small, v1.0.0 1 fits, v0.9.0 1 "
	if s := strings.Join(got, ", "); s != want {
		t.Errorf("\n got %s\nwant %s", s, want)
	}
	if r := h.Find("1.0.1"); r == nil || r.Expected != "v1.1.0" || r.Previous != "v1.0.0" || h.Find("v9") != nil {
		t.Errorf("%+v", r)
	}
}

// A mended line of old releases that is merged later keeps its commits.
func TestBranches(t *testing.T) {
	c := func(n byte, msg string, parents ...byte) *repo.Commit {
		x := &repo.Commit{Hash: repo.Hash{n}, Message: msg}
		for _, p := range parents {
			x.Parents = append(x.Parents, repo.Hash{p})
		}
		return x
	}
	log := []*repo.Commit{c(5, "Merge branch old!: x", 4, 3), c(4, "feat: new", 1), c(3, "fix: old", 1), c(1, "feat: start")}
	tags := []repo.Tag{{Name: "v1.0.0", Commit: repo.Hash{1}}, {Name: "v1.0.1", Commit: repo.Hash{3}}, {Name: "v1.1.0", Commit: repo.Hash{5}}, {Name: "v1.1.1", Commit: repo.Hash{9}}}
	h := Build(config.Default(), log, tags, "")
	if r := h.Find("v1.1.0"); len(r.Changes) != 2 || !r.Changes[0].Merge || r.Verdict != Fits || len(h.Find("v1.0.1").Changes) != 1 {
		t.Errorf("%+v", r)
	}
	log = append([]*repo.Commit{c(6, "fix: more", 5)}, log...)
	if n := Build(config.Default(), log, tags, "").Next; n.Tag != "v1.1.1" || !n.Taken {
		t.Errorf("%+v", n)
	}
}
