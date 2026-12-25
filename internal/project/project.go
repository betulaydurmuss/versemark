// Package project holds a repository together with its settings and what
// was worked out about it, and reads it again when it changes.
package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/betulaydurmuss/versemark/internal/changelog"
	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/lint"
	"github.com/betulaydurmuss/versemark/internal/repo"
)

// Snapshot is a repository at one moment. It is never changed.
type Snapshot struct {
	Dir     string
	Name    string
	Branch  string
	Shallow bool
	Web     string // address for links, may be empty
	Conf    *config.Config
	History *history.History
	Commits int
	// Changelog is the text of the changelog file, empty if there is none.
	Changelog string
	Read      time.Time

	log   []*repo.Commit
	tags  []repo.Tag
	state string
}

// Read reads a repository. limit bounds the number of commits.
func Read(dir string, limit int) (*Snapshot, error) {
	r, err := repo.Open(dir)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	s := &Snapshot{Dir: r.Dir, Name: filepath.Base(r.Dir), Shallow: r.Shallow(), Read: time.Now().UTC()}
	if s.state, err = state(r); err != nil {
		return nil, err
	}
	if s.Conf, err = config.Load(r.Dir); err != nil {
		return nil, err
	}
	head, branch, err := r.Head()
	if err != nil {
		return nil, err
	}
	s.Branch = branch
	if s.log, err = r.Log(head, limit); err != nil {
		return nil, err
	}
	if s.tags, err = r.Tags(); err != nil {
		return nil, err
	}
	s.Commits = len(s.log)
	s.Web = config.WebAddress(s.Conf.Repository)
	if s.Web == "" {
		s.Web = config.WebAddress(r.Remote())
	}
	b, err := os.ReadFile(filepath.Join(r.Dir, s.Conf.Changelog)) //nolint:gosec // a plain name in the folder the user named
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	s.Changelog = string(b)
	s.History = s.For("")
	return s, nil
}

// For works the history out for a pre-release channel.
func (s *Snapshot) For(channel string) *history.History {
	return history.Build(s.Conf, s.log, s.tags, channel)
}

// Links returns the links of the repository.
func (s *Snapshot) Links() changelog.Links { return changelog.LinksTo(s.Web) }

// Releases returns the releases for the changelog, newest first. With a
// date the next release is among them.
func (s *Snapshot) Releases(h *history.History, next time.Time) []*history.Release {
	out := h.Releases
	if !next.IsZero() {
		if up := h.Upcoming(next); up != nil {
			out = append([]*history.Release{up}, out...)
		}
	}
	return out
}

// Check reads the message of a change; reverts made by git and merges are
// fine as they are.
func (s *Snapshot) Check(c history.Change) *lint.Result {
	if c.Merge {
		return &lint.Result{Problems: []lint.Problem{}, Message: c.Message}
	}
	return lint.Check(s.Conf, c.Text)
}

// state tells one version of a repository from the next.
func state(r *repo.Repo) (string, error) {
	s, err := r.State()
	if err != nil {
		return "", err
	}
	names := []string{config.File, config.Default().Changelog}
	if c, err := config.Load(r.Dir); err == nil {
		names[1] = c.Changelog
	}
	for _, n := range names {
		if info, err := os.Stat(filepath.Join(r.Dir, n)); err == nil {
			s += "\n" + n + " " + info.ModTime().String()
		}
	}
	return s, nil
}

// Live is a repository that is watched.
type Live struct {
	mu    sync.Mutex
	limit int
	now   *Snapshot
	err   string // of the last try to read it again
	tried string // state of that try
	count int
	subs  map[chan struct{}]bool
}

// Watch reads a repository to be watched.
func Watch(dir string, limit int) (*Live, error) {
	s, err := Read(dir, limit)
	if err != nil {
		return nil, err
	}
	return &Live{limit: limit, now: s, count: 1, subs: map[chan struct{}]bool{}}, nil
}

// Now returns the last snapshot, how often it was read and what went wrong
// since.
func (l *Live) Now() (*Snapshot, int, string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.now, l.count, l.err
}

// Refresh looks whether the repository changed and reads it again. When
// that fails the last snapshot stays.
func (l *Live) Refresh() {
	l.mu.Lock()
	dir, last, tried, failed := l.now.Dir, l.now.state, l.tried, l.err
	l.mu.Unlock()
	at := ""
	r, err := repo.Open(dir)
	if err == nil {
		at, err = state(r)
		r.Close()
	}
	if err == nil && (at == last && failed == "" || at == tried && failed != "") {
		return
	}
	var next *Snapshot
	if err == nil {
		next, err = Read(dir, l.limit)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tried = at
	if err != nil {
		if l.err == err.Error() {
			return
		}
		l.err = err.Error()
	} else {
		l.now, l.err = next, ""
	}
	l.count++
	for c := range l.subs {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

// Subscribe returns a channel that gets a value after changes, and a
// function that ends that.
func (l *Live) Subscribe() (<-chan struct{}, func()) {
	c := make(chan struct{}, 1)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.subs[c] = true
	return c, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.subs, c)
	}
}

// With is the history as if one more commit had been made.
func (s *Snapshot) With(text string) *history.History {
	c := &repo.Commit{Message: text, Date: time.Now()}
	if len(s.log) > 0 {
		c.Parents = []repo.Hash{s.log[0].Hash}
	}
	return history.Build(s.Conf, append([]*repo.Commit{c}, s.log...), s.tags, "")
}
