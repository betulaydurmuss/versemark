package main

import (
	"bytes"
	"strings"
	"testing"
)

func call(args ...string) (code int, stdout, stderr string) {
	var o, e bytes.Buffer
	code = run(args, &o, &e)
	return code, o.String(), e.String()
}

// demoDir writes the made-up repository and returns its folder.
func demoDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if code, _, stderr := call("demo", "-dir", dir); code != 0 {
		t.Fatal(stderr)
	}
	return dir
}

type use struct {
	args string
	code int
	want string
}

// try runs commands. DIR in the arguments stands for dir.
func try(t *testing.T, dir string, uses []use) {
	t.Helper()
	for _, c := range uses {
		args := strings.Fields(strings.ReplaceAll(c.args, "DIR", dir))
		if code, out, stderr := call(args...); code != c.code || !strings.Contains(out+stderr, c.want) {
			t.Errorf("%s: exit %d, no %q in %.600s%s", c.args, code, c.want, out, stderr)
		}
	}
}

func TestUsage(t *testing.T) {
	try(t, "", []use{
		{"version", 0, "versemark dev"},
		{"", 2, "usage: versemark <command>"},
		{"help", 2, "commands:"},
		{"nope", 2, `unknown command "nope"`},
		{"next -nope", 2, "not defined"},
	})
}
