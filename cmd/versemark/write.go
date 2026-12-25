package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/changelog"
	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/demo"
)

func init() {
	register(command{"changelog", "add missing releases to the changelog", changelogCmd})
	register(command{"init", "write the settings into a repository", initCmd})
	register(command{"demo", "write a made-up repository to try things on", demoCmd})
}

func changelogCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("changelog", stderr)
	pre := preFlag(fs.flags)
	write := fs.Bool("write", false, "write the file instead of printing it")
	release := fs.Bool("release", false, "add the next release, too, with the date of today")
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	h, err := upcoming(p, *pre)
	if err != nil {
		return err
	}
	var day time.Time
	if *release {
		day = time.Now()
	}
	text, added := changelog.Merge(p.Changelog, p.Conf, p.Links(), p.Releases(h, day))
	if !*write {
		_, err := io.WriteString(stdout, text)
		return err
	}
	if len(added) == 0 {
		_, err := fmt.Fprintln(stdout, p.Conf.Changelog, "has all releases")
		return err
	}
	if err := replace(filepath.Join(p.Dir, p.Conf.Changelog), text); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "%s: added %s\n", p.Conf.Changelog, strings.Join(added, ", "))
	return err
}

// replace writes a file next to the old one and swaps them, so that a
// changelog is never left half written.
func replace(name, text string) error {
	mode := os.FileMode(0o644)
	if info, err := os.Lstat(name); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a plain file", name)
		}
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(name), ".versemark-*")
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Chmod(f.Name(), mode)
	}
	if err == nil {
		err = os.Rename(f.Name(), name)
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}

func initCmd(args []string, stdout, stderr io.Writer) error {
	fs := newSource("init", stderr)
	p, err := fs.open(args)
	if err != nil {
		return err
	}
	b, err := config.Default().Write()
	if err != nil {
		return err
	}
	name := filepath.Join(p.Dir, config.File)
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // settings are for everybody who works there
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s is there already", name)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "wrote", name)
	return err
}

func demoCmd(args []string, stdout, stderr io.Writer) error {
	fs := newFlags("demo", stderr, "")
	dir := fs.String("dir", "", "new folder for the repository")
	if err := fs.read(args); err != nil {
		return err
	}
	if *dir == "" {
		return errors.New("name a new folder with -dir")
	}
	if es, err := os.ReadDir(*dir); err == nil && len(es) > 0 {
		return fmt.Errorf("%s is not empty", *dir)
	}
	if err := demo.Write(*dir); err != nil {
		return err
	}
	_, err := fmt.Fprintf(stdout, "wrote a made-up repository to %s\ntry: versemark next %s\n", *dir, *dir)
	return err
}
