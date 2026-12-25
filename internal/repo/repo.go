// Package repo reads the history of a git repository straight from its
// folder. It runs no program and writes nothing.
package repo

import (
	"bytes"
	"container/heap"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Commit is a commit without its files.
type Commit struct {
	Hash    Hash      `json:"hash"`
	Parents []Hash    `json:"parents"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"` // of the committer
	Message string    `json:"message"`
}

// Tag is a tag and the commit it stands for.
type Tag struct {
	Name   string    `json:"name"`
	Commit Hash      `json:"commit"`
	Date   time.Time `json:"date"` // zero for a tag without a message
}

// Repo is an open repository.
type Repo struct {
	Dir     string // the working folder, or the bare repository
	git     string
	common  string // where refs and objects are, for linked worktrees
	objects *objects
	shallow map[Hash]bool
}

// Open finds the repository a folder belongs to.
func Open(dir string) (*Repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(abs); err != nil {
		return nil, err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if git, ok := gitDir(d); ok {
			return open(d, git)
		}
		if filepath.Dir(d) == d {
			return nil, fmt.Errorf("%s is not in a git repository", dir)
		}
	}
}

// gitDir looks for the repository data of a folder: .git, the place a .git
// file names, or the folder itself when it is bare.
func gitDir(d string) (string, bool) {
	name := filepath.Join(d, ".git")
	if info, err := os.Stat(name); err == nil {
		if info.IsDir() {
			return name, true
		}
		b, err := os.ReadFile(name) //nolint:gosec // reading the repository the user named is the point
		to, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
		if err != nil || !ok {
			return "", false
		}
		if !filepath.IsAbs(to) {
			to = filepath.Join(d, to)
		}
		return to, true
	}
	for _, n := range []string{"HEAD", "objects", "refs"} {
		if _, err := os.Stat(filepath.Join(d, n)); err != nil {
			return "", false
		}
	}
	return d, true
}

func open(dir, git string) (*Repo, error) {
	r := &Repo{Dir: dir, git: git, common: git, shallow: map[Hash]bool{}}
	if b, err := os.ReadFile(filepath.Join(git, "commondir")); err == nil { //nolint:gosec // part of the repository
		r.common = strings.TrimSpace(string(b))
		if !filepath.IsAbs(r.common) {
			r.common = filepath.Join(git, r.common)
		}
	}
	conf := strings.ToLower(r.config())
	if strings.Contains(conf, "refstorage = reftable") {
		return nil, errors.New("this repository keeps its refs in a reftable, which is not supported yet")
	}
	if strings.Contains(conf, "objectformat = sha256") {
		return nil, errors.New("this repository uses SHA-256, which is not supported yet")
	}
	if b, err := os.ReadFile(filepath.Join(r.common, "shallow")); err == nil { //nolint:gosec // part of the repository
		for _, l := range strings.Fields(string(b)) {
			if h, err := ParseHash(l); err == nil {
				r.shallow[h] = true
			}
		}
	}
	var err error
	r.objects, err = openObjects(filepath.Join(r.common, "objects"))
	return r, err
}

// Close lets go of the files.
func (r *Repo) Close() { r.objects.close() }

// Shallow tells whether older history is missing from this clone.
func (r *Repo) Shallow() bool { return len(r.shallow) > 0 }

func (r *Repo) config() string {
	b, err := os.ReadFile(filepath.Join(r.common, "config")) //nolint:gosec // part of the repository
	if err != nil {
		return ""
	}
	return string(b)
}

// Remote returns the address of origin, empty if there is none.
func (r *Repo) Remote() string {
	in := false
	for _, l := range strings.Split(r.config(), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == `[remote "origin"]`
			continue
		}
		if k, v, ok := strings.Cut(l, "="); in && ok && strings.TrimSpace(k) == "url" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// refs returns every ref below refs/tags/ and refs/heads/. Loose ones go
// before packed ones.
func (r *Repo) refs() (map[string]Hash, error) {
	out := map[string]Hash{}
	if b, err := os.ReadFile(filepath.Join(r.common, "packed-refs")); err == nil { //nolint:gosec // part of the repository
		for _, l := range strings.Split(string(b), "\n") {
			hex, name, ok := strings.Cut(strings.TrimSpace(l), " ")
			if h, err := ParseHash(hex); ok && err == nil {
				out[name] = h
			}
		}
	}
	for _, kind := range []string{"tags", "heads"} {
		root := filepath.Join(r.common, "refs", kind)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p) //nolint:gosec // part of the repository
			if err != nil {
				return err
			}
			if h, err := ParseHash(strings.TrimSpace(string(b))); err == nil {
				rel, _ := filepath.Rel(r.common, p)
				out[filepath.ToSlash(rel)] = h
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Head returns the commit that is checked out and its branch; the branch is
// empty for a detached head, the hash zero before the first commit.
func (r *Repo) Head() (Hash, string, error) {
	b, err := os.ReadFile(filepath.Join(r.git, "HEAD")) //nolint:gosec // part of the repository
	if err != nil {
		return Hash{}, "", err
	}
	s := strings.TrimSpace(string(b))
	name, ok := strings.CutPrefix(s, "ref: ")
	if !ok {
		h, err := ParseHash(s)
		return h, "", err
	}
	refs, err := r.refs()
	return refs[name], strings.TrimPrefix(name, "refs/heads/"), err
}

// Tags returns the tags that stand for commits, by name.
func (r *Repo) Tags() ([]Tag, error) {
	refs, err := r.refs()
	if err != nil {
		return nil, err
	}
	var out []Tag
	for name, h := range refs {
		name, ok := strings.CutPrefix(name, "refs/tags/")
		if !ok {
			continue
		}
		t := Tag{Name: name}
		for range 8 { // a tag may stand for another tag
			kind, b, err := r.objects.read(h)
			if err != nil {
				return nil, fmt.Errorf("tag %s: %w", name, err)
			}
			if kind != "tag" {
				if kind == "commit" {
					t.Commit = h
					out = append(out, t)
				}
				break
			}
			head := headers(b)
			if h, err = ParseHash(head.first("object")); err != nil {
				return nil, fmt.Errorf("tag %s: %w", name, err)
			}
			if t.Date.IsZero() {
				_, t.Date = person(head.first("tagger"))
			}
		}
	}
	slices.SortFunc(out, func(a, b Tag) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// Commit reads one commit.
func (r *Repo) Commit(h Hash) (*Commit, error) {
	kind, b, err := r.objects.read(h)
	if err == nil && kind != "commit" {
		err = fmt.Errorf("it is a %s and not a commit", kind)
	}
	if err != nil {
		return nil, fmt.Errorf("commit %s: %w", h.Short(), err)
	}
	head := headers(b)
	c := &Commit{Hash: h}
	c.Author, _ = person(head.first("author"))
	_, c.Date = person(head.first("committer"))
	if !r.shallow[h] {
		for _, p := range head["parent"] {
			ph, err := ParseHash(p)
			if err != nil {
				return nil, fmt.Errorf("commit %s: %w", h.Short(), err)
			}
			c.Parents = append(c.Parents, ph)
		}
	}
	if _, msg, ok := bytes.Cut(b, []byte("\n\n")); ok {
		c.Message = strings.ToValidUTF8(strings.TrimRight(string(msg), "\n"), "\uFFFD")
	}
	return c, nil
}

type fields map[string][]string

func (f fields) first(k string) string {
	if len(f[k]) == 0 {
		return ""
	}
	return f[k][0]
}

// headers reads the lines before the message. Lines that start with a
// space go on with the one before, such as signatures, and are not needed.
func headers(b []byte) fields {
	out := fields{}
	top, _, _ := bytes.Cut(b, []byte("\n\n"))
	for _, l := range strings.Split(string(top), "\n") {
		if k, v, ok := strings.Cut(l, " "); ok && k != "" {
			out[k] = append(out[k], v)
		}
	}
	return out
}

// person reads "Name <mail> 1700000000 +0300"; the mail address is left
// out, nothing here needs it.
func person(s string) (string, time.Time) {
	name, rest, _ := strings.Cut(s, "<")
	name = strings.ToValidUTF8(strings.TrimSpace(name), "\uFFFD")
	_, rest, _ = strings.Cut(rest, "> ")
	sec, zone, _ := strings.Cut(rest, " ")
	n, err := strconv.ParseInt(sec, 10, 64)
	if err != nil {
		return name, time.Time{}
	}
	at := time.Unix(n, 0).UTC()
	if z, err := time.Parse("-0700", zone); err == nil {
		_, off := z.Zone()
		at = at.In(time.FixedZone("", off))
	}
	return name, at
}

// Log goes through the commits reachable from a commit, newest first and
// never a parent before its child. It stops with an error after limit
// commits.
func (r *Repo) Log(from Hash, limit int) ([]*Commit, error) {
	if from == (Hash{}) {
		return nil, nil
	}
	known := map[Hash]*Commit{}
	children := map[Hash]int{}
	todo := []Hash{from}
	for len(todo) > 0 {
		h := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if known[h] != nil {
			continue
		}
		if len(known) == limit {
			return nil, fmt.Errorf("the history has more than %d commits; raise -max-commits", limit)
		}
		c, err := r.Commit(h)
		if err != nil {
			return nil, err
		}
		known[h] = c
		for _, p := range c.Parents {
			children[p]++
			todo = append(todo, p)
		}
	}
	out := make([]*Commit, 0, len(known))
	ready := &newest{known[from]}
	for ready.Len() > 0 {
		c := heap.Pop(ready).(*Commit)
		out = append(out, c)
		for _, p := range c.Parents {
			if children[p]--; children[p] == 0 {
				heap.Push(ready, known[p])
			}
		}
	}
	return out, nil
}

type newest []*Commit

func (n newest) Len() int      { return len(n) }
func (n newest) Swap(i, j int) { n[i], n[j] = n[j], n[i] }
func (n newest) Less(i, j int) bool {
	if !n[i].Date.Equal(n[j].Date) {
		return n[i].Date.After(n[j].Date)
	}
	return bytes.Compare(n[i].Hash[:], n[j].Hash[:]) < 0
}
func (n *newest) Push(x any) { *n = append(*n, x.(*Commit)) }
func (n *newest) Pop() any {
	old := *n
	x := old[len(old)-1]
	*n = old[:len(old)-1]
	return x
}

// State is a text that changes when the head or any tag does.
func (r *Repo) State() (string, error) {
	head, branch, err := r.Head()
	if err != nil {
		return "", err
	}
	refs, err := r.refs()
	if err != nil {
		return "", err
	}
	out := []string{branch + " " + head.String()}
	for name, h := range refs {
		if strings.HasPrefix(name, "refs/tags/") {
			out = append(out, name+" "+h.String())
		}
	}
	slices.Sort(out[1:])
	return strings.Join(out, "\n"), nil
}
