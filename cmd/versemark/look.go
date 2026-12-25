package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/betulaydurmuss/versemark/internal/changelog"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/project"
	"github.com/betulaydurmuss/versemark/internal/report"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

func init() {
	register(command{"next", "tell the version that comes next, and why", nextCmd})
	register(command{"notes", "write the notes of a release", notesCmd})
	register(command{"releases", "list releases and check their numbers", releasesCmd})
}

// source are the flags of commands that read a repository.
type source struct {
	*flags
	limit *int
}

func newSource(name string, stderr io.Writer) source {
	fs := newFlags(name, stderr, "[folder]")
	return source{fs, fs.Int("max-commits", 100_000, "give up on a longer history")}
}

func (s source) dir() string {
	if len(s.args) > 0 {
		return s.args[0]
	}
	return "."
}

func (s source) open(args []string) (*project.Snapshot, error) {
	if err := s.read(args); err != nil {
		return nil, err
	}
	if len(s.args) > 1 {
		return nil, errors.New("name one folder")
	}
	p, err := project.Read(s.dir(), *s.limit)
	if err == nil && p.Shallow {
		fmt.Fprintln(s.Output(), "versemark: this clone is shallow; releases may be missing, fetch the whole history for a sure answer")
	}
	return p, err
}

func formatFlag(fs *flags) *string {
	format := report.Table
	fs.Func("format", "how to write it: table (default), markdown or json", func(s string) error {
		if !slices.Contains([]string{report.Table, report.Markdown, report.JSON}, s) {
			return errors.New("use table, markdown or json")
		}
		format = s
		return nil
	})
	return &format
}

func preFlag(fs *flags) *string {
	return fs.String("pre", "", "aim at a pre-release of this channel, such as beta")
}

func upcoming(p *project.Snapshot, channel string) (*history.History, error) {
	if !semver.ValidChannel(channel) {
		return nil, fmt.Errorf("-pre: %q is not a word such as beta", channel)
	}
	return p.For(channel), nil
}

func nextCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("next", stderr)
	format, pre := formatFlag(fs.flags), preFlag(fs.flags)
	tag := fs.Bool("tag", false, "print only the tag; exit 1 when no release is needed")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	h, err := upcoming(p, *pre)
	if err != nil {
		return err
	}
	if !*tag {
		return report.Next(stdout, *format, h.Next)
	}
	if h.Next.Tag == "" {
		return errFailed
	}
	_, err = fmt.Fprintln(stdout, h.Next.Tag)
	return err
}

func notesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("notes", stderr)
	pre := preFlag(fs.flags)
	name := fs.String("release", "", "a release that is out, by its tag; otherwise the next one")
	title := fs.Bool("title", false, "write the heading, too")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	h, err := upcoming(p, *pre)
	if err != nil {
		return err
	}
	r := h.Upcoming(time.Now())
	if *name != "" {
		if r = h.Find(*name); r == nil {
			return fmt.Errorf("there is no release %q", *name)
		}
	}
	if r == nil {
		return errors.New(h.Next.Why + "; name an older release with -release")
	}
	text := changelog.Notes(p.Conf, p.Links(), r)
	if *title {
		text = "## " + changelog.Title(p.Links(), r) + "\n\n" + text
	}
	_, err = io.WriteString(stdout, text)
	return err
}

func releasesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("releases", stderr)
	format := formatFlag(fs.flags)
	strict := fs.Bool("strict", false, "exit 1 when a number is too small for its changes")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	rels := p.History.Releases
	if err := report.Releases(stdout, *format, rels); err != nil {
		return err
	}
	if *strict && slices.ContainsFunc(rels, func(r *history.Release) bool { return r.Verdict == history.TooSmall }) {
		return errFailed
	}
	return nil
}
