package repo

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1" //nolint:gosec // git names its objects with SHA-1
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Builder makes a small repository out of nothing, for demos and tests. Its
// commits hold no files.
type Builder struct {
	dir string
	now time.Time
	err error
}

// Create starts a repository in a folder that has none.
func Create(dir string) (*Builder, error) {
	git := filepath.Join(dir, ".git")
	if _, err := os.Stat(git); err == nil {
		return nil, fmt.Errorf("%s is a repository already", dir)
	}
	for _, d := range []string{"objects/info", "objects/pack", "refs/heads", "refs/tags"} {
		if err := os.MkdirAll(filepath.Join(git, d), 0o750); err != nil {
			return nil, err
		}
	}
	b := &Builder{dir: git}
	b.file("HEAD", "ref: refs/heads/main\n")
	b.file("config", "[core]\n\trepositoryformatversion = 0\n\tfilemode = false\n\tbare = false\n")
	return b, b.err
}

func (b *Builder) file(name, text string) {
	p := filepath.Join(b.dir, filepath.FromSlash(name))
	if b.err == nil {
		b.err = os.MkdirAll(filepath.Dir(p), 0o750)
	}
	if b.err == nil {
		b.err = os.WriteFile(p, []byte(text), 0o600)
	}
}

// Remote names the address of origin.
func (b *Builder) Remote(url string) {
	b.file("config", "[core]\n\trepositoryformatversion = 0\n\tfilemode = false\n\tbare = false\n[remote \"origin\"]\n\turl = "+url+"\n")
}

func (b *Builder) object(kind, text string) Hash {
	data := fmt.Sprintf("%s %d\x00%s", kind, len(text), text)
	h := Hash(sha1.Sum([]byte(data))) //nolint:gosec // see above
	var buf bytes.Buffer
	z := zlib.NewWriter(&buf)
	_, _ = z.Write([]byte(data)) // a buffer takes everything
	_ = z.Close()
	s := h.String()
	b.file("objects/"+s[:2]+"/"+s[2:], buf.String())
	return h
}

func who(name string, at time.Time) string {
	mail := strings.ToLower(strings.ReplaceAll(name, " ", ".")) + "@example.com"
	return fmt.Sprintf("%s <%s> %d %s", name, mail, at.Unix(), at.Format("-0700"))
}

// Commit adds a commit on top of others.
func (b *Builder) Commit(author string, at time.Time, message string, parents ...Hash) Hash {
	text := "tree " + b.object("tree", "").String() + "\n"
	for _, p := range parents {
		text += "parent " + p.String() + "\n"
	}
	b.now = at
	return b.object("commit", text+"author "+who(author, at)+"\ncommitter "+who(author, at)+"\n\n"+message+"\n")
}

// Tag names a commit; with a message the tag is an object of its own.
func (b *Builder) Tag(name string, h Hash, message string) {
	if message != "" {
		h = b.object("tag", "object "+h.String()+"\ntype commit\ntag "+name+"\ntagger "+who("Sam Example", b.now)+"\n\n"+message+"\n")
	}
	b.file("refs/tags/"+name, h.String()+"\n")
}

// Finish points the branch main at a commit.
func (b *Builder) Finish(h Hash) error {
	b.file("refs/heads/main", h.String()+"\n")
	return b.err
}
