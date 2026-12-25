package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/betulaydurmuss/versemark/internal/changelog"
	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/lint"
	"github.com/betulaydurmuss/versemark/internal/message"
	"github.com/betulaydurmuss/versemark/internal/project"
	"github.com/betulaydurmuss/versemark/internal/report"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

func init() {
	register(command{"next", "tell the version that comes next, and why", nextCmd})
	register(command{"notes", "write the notes of a release", notesCmd})
	register(command{"releases", "list releases and check their numbers", releasesCmd})
	register(command{"check", "check commit messages", checkCmd})
	register(command{"rules", "list the rules for messages", rulesCmd})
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

func checkCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("check", stderr)
	format := formatFlag(fs.flags)
	all := fs.Bool("all", false, "check the commits of all releases, not only new ones")
	file := fs.String("message", "", "check the message in this file, - for standard input")
	strict := fs.Bool("strict", false, "exit 1 for warnings, too")
	if err := fs.read(args); err != nil {
		return err
	}
	var cs []report.Checked
	if *file != "" {
		c, err := checkFile(fs.dir(), *file)
		if err != nil {
			return err
		}
		cs = append(cs, c)
	} else {
		p, err := source{newFlags("check", stderr, ""), fs.limit}.open(fs.args)
		if err != nil {
			return err
		}
		cs = checkHistory(p, *all)
	}
	if err := report.Checks(stdout, *format, cs); err != nil {
		return err
	}
	for _, c := range cs {
		if c.Result.Bad() || *strict && slices.ContainsFunc(c.Result.Problems, func(p lint.Problem) bool { return p.Level == lint.Warn }) {
			return errFailed
		}
	}
	return nil
}

func checkHistory(p *project.Snapshot, all bool) []report.Checked {
	changes := p.History.Unreleased
	if all {
		for _, r := range p.History.Releases {
			changes = slices.Concat(changes, r.Changes)
		}
	}
	out := make([]report.Checked, 0, len(changes))
	for _, c := range changes {
		out = append(out, report.Checked{Name: c.Hash.Short(), Header: c.Message.Header, Result: p.Check(c)})
	}
	return out
}

const maxMessage = 1 << 20

func checkFile(dir, name string) (report.Checked, error) {
	conf, err := config.Load(dir)
	if err != nil {
		return report.Checked{}, err
	}
	in := os.Stdin
	if name != "-" {
		if in, err = os.Open(name); err != nil { //nolint:gosec // the file the user named
			return report.Checked{}, err
		}
		defer in.Close()
	}
	b, err := io.ReadAll(io.LimitReader(in, maxMessage))
	r := lint.Check(conf, message.Clean(string(b)))
	return report.Checked{Name: name, Header: r.Message.Header, Result: r}, err
}

func rulesCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("rules", stderr, "")
	format := formatFlag(fs)
	if err := fs.read(args); err != nil {
		return err
	}
	return report.Rules(stdout, *format)
}
