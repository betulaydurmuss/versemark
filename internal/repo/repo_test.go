package repo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 3, 1, 9, 0, 0, 0, time.FixedZone("", 3*3600))

// sample has a side branch: 0-1-2-4 with 3 on 1, merged by 4.
func sample(t *testing.T) (string, []Hash) {
	t.Helper()
	dir := t.TempDir()
	b, err := Create(dir)
	if err != nil {
		t.Fatal(err)
	}
	b.Remote("git@example.com:shop/tea.git")
	at := func(i int) time.Time { return start.Add(time.Duration(i) * time.Hour) }
	c := []Hash{b.Commit("Ada Example", at(0), "feat: one\n\nbody\n\nRefs: #1")}
	c = append(c, b.Commit("Ada Example", at(1), "fix: two", c[0]))
	c = append(c, b.Commit("Sam Example", at(2), "fix: three", c[1]))
	c = append(c, b.Commit("Ada Example", at(3), "feat: side", c[1]))
	c = append(c, b.Commit("Sam Example", at(4), "Merge side", c[2], c[3]))
	b.Tag("v1.0.0", c[0], "first")
	b.Tag("v1.0.1", c[1], "")
	b.Tag("group/x", c[2], "")
	if err := b.Finish(c[4]); err != nil {
		t.Fatal(err)
	}
	return dir, c
}

func check(t *testing.T, dir string, c []Hash) {
	t.Helper()
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	head, branch, err := r.Head()
	if err != nil || head != c[4] || branch != "main" {
		t.Fatalf("head: %v %q %v", head, branch, err)
	}
	log, err := r.Log(head, 100)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, x := range log {
		subject, _, _ := strings.Cut(x.Message, "\n")
		got = append(got, subject)
	}
	if s := strings.Join(got, ", "); s != "Merge side, feat: side, fix: three, fix: two, feat: one" {
		t.Errorf("log: %s", s)
	}
	last := log[4]
	if last.Author != "Ada Example" || !last.Date.Equal(start) || last.Date.Hour() != 9 || last.Message != "feat: one\n\nbody\n\nRefs: #1" {
		t.Errorf("%+v", last)
	}
	tags, err := r.Tags()
	if err != nil || len(tags) != 3 || tags[1].Name != "v1.0.0" || tags[1].Commit != c[0] || tags[1].Date.IsZero() || !tags[2].Date.IsZero() {
		t.Errorf("tags: %+v %v", tags, err)
	}
	if r.Remote() != "git@example.com:shop/tea.git" {
		t.Errorf("remote: %s", r.Remote())
	}
}

func TestLooseObjects(t *testing.T) {
	dir, c := sample(t)
	check(t, dir, c)
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	check(t, sub, c)                        // from a folder inside
	check(t, filepath.Join(dir, ".git"), c) // and as a bare one
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func needGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git here")
	}
}

// git packs the same repository, with deltas and packed refs.
func TestPacks(t *testing.T) {
	needGit(t)
	dir, c := sample(t)
	git(t, dir, "fsck", "--strict")
	b := &Builder{dir: filepath.Join(dir, ".git")}
	long := strings.Repeat("A line that all of these messages share, so that deltas pay off.\n", 30)
	top := c[4]
	for i := range 40 {
		top = b.Commit("Ada Example", start.Add(time.Duration(10+i)*time.Hour), fmt.Sprintf("fix: %d\n\n%s%d", i, long, i), top)
	}
	if err := b.Finish(top); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "gc", "-q", "--prune=now")
	if v := git(t, dir, "verify-pack", "-v", filepath.Join(dir, ".git", "objects", "pack", packName(t, dir))); !strings.Contains(v, "chain length") {
		t.Fatal("no deltas to test with")
	}
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	head, _, _ := r.Head()
	log, err := r.Log(head, 100)
	if err != nil || len(log) != 45 {
		t.Fatalf("%d commits: %v", len(log), err)
	}
	for i, x := range log[:40] {
		if want := fmt.Sprintf("fix: %d\n\n%s%d", 39-i, long, 39-i); x.Message != want {
			t.Fatalf("commit %d: %.40q", i, x.Message)
		}
	}
	if _, err := r.Log(head, 10); err == nil {
		t.Error("no limit")
	}
	r.Close()

	// A clone that borrows its objects, a worktree and a shallow clone.
	other := filepath.Join(t.TempDir(), "other")
	git(t, dir, "clone", "-q", "--shared", dir, other)
	git(t, dir, "clone", "-q", "--depth", "3", "file://"+filepath.ToSlash(dir), other+"-shallow")
	git(t, dir, "worktree", "add", "-q", "--detach", other+"-tree", "v1.0.0")
	for name, want := range map[string]int{other: 45, other + "-shallow": 3, other + "-tree": 1} {
		r, err := Open(name)
		if err != nil {
			t.Fatal(err)
		}
		head, _, err := r.Head()
		if err != nil {
			t.Fatal(err)
		}
		log, err := r.Log(head, 100)
		if err != nil || len(log) != want || r.Shallow() != (want == 3) {
			t.Errorf("%s: %d commits, %v", name, len(log), err)
		}
		r.Close()
	}
}

func packName(t *testing.T, dir string) string {
	t.Helper()
	names, _ := filepath.Glob(filepath.Join(dir, ".git", "objects", "pack", "*.idx"))
	if len(names) != 1 {
		t.Fatal(names)
	}
	return filepath.Base(names[0])
}

func TestState(t *testing.T) {
	dir, c := sample(t)
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	before, _ := r.State()
	(&Builder{dir: filepath.Join(dir, ".git")}).Tag("v2.0.0", c[4], "")
	if after, err := r.State(); err != nil || after == before {
		t.Error("a new tag went unnoticed", err)
	}
}

func TestOpenRefuses(t *testing.T) {
	if _, err := Open(filepath.Join(t.TempDir(), "gone")); err == nil {
		t.Error("opened nothing")
	}
	dir, _ := sample(t)
	for _, conf := range []string{"[extensions]\n\tobjectFormat = sha256\n", "[extensions]\n\trefStorage = reftable\n"} {
		if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte(conf), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(dir); err == nil || !strings.Contains(err.Error(), "not supported") {
			t.Errorf("%q: %v", conf, err)
		}
	}
	if _, err := Create(dir); err == nil {
		t.Error("made a repository over another")
	}
}

func TestPatch(t *testing.T) {
	base := []byte("hello world")
	ok := append([]byte{11, 9, 0x90, 5, 4}, " tea"...)
	if got, err := patch(base, ok); err != nil || string(got) != "hello tea" {
		t.Errorf("%q %v", got, err)
	}
	for _, d := range []string{"", "\x0a\x01", "\x0b\x05\x90\x05\x00", "\x0b\x05\x91\x0a\x05", "\x0b\x05\x05ab", "\x0b\x05\x90", "\x0b\x09\x90\x05", "\x0b\xff\xff\xff\xff\x0f"} {
		if got, err := patch(base, []byte(d)); err == nil {
			t.Errorf("%q gave %q", d, got)
		}
	}
}

func FuzzPatch(f *testing.F) {
	f.Add([]byte("hello world"), []byte("\x0b\x05\x90\x05"))
	f.Fuzz(func(t *testing.T, base, d []byte) {
		if out, err := patch(base, d); err == nil && len(out) > maxObject {
			t.Error("too large")
		}
	})
}
