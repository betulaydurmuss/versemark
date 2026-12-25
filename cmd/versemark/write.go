package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/demo"
)

func init() {
	register(command{"init", "write the settings into a repository", initCmd})
	register(command{"demo", "write a made-up repository to try things on", demoCmd})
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
