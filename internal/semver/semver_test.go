package semver

import (
	"slices"
	"testing"
)

func parse(t *testing.T, s string) Version {
	t.Helper()
	v, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParse(t *testing.T) {
	for _, s := range []string{"0.0.0", "1.2.3", "1.0.0-alpha.1", "1.0.0-0.3.7", "1.0.0-x-y.7z", "1.0.0+build.01", "1.0.0-rc.1+abc"} {
		if got := parse(t, s).String(); got != s {
			t.Errorf("%s became %s", s, got)
		}
	}
	for _, s := range []string{"", "1", "1.2", "v1.2.3", "01.2.3", "1.2.3-", "1.2.3-01", "1.2.3-a..b", "1.2.3+", "1.2.3 ", "99999999999999999999.0.0"} {
		if v, err := Parse(s); err == nil {
			t.Errorf("%q was read as %v", s, v)
		}
	}
}

// The order given in the specification, and a few more.
func TestCompare(t *testing.T) {
	order := []string{
		"0.9.9", "1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11",
		"1.0.0-beta.99999999999999999999999", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.2.0", "2.0.0", "10.0.0",
	}
	for i, a := range order {
		for j, b := range order {
			got := Compare(parse(t, a), parse(t, b))
			if (got < 0) != (i < j) || (got == 0) != (i == j) {
				t.Errorf("%s against %s: %d", a, b, got)
			}
		}
	}
	if Compare(parse(t, "1.0.0+a"), parse(t, "1.0.0+b")) != 0 {
		t.Error("build metadata counts")
	}
}

func TestRaise(t *testing.T) {
	v := parse(t, "1.2.3")
	var got []string
	for _, l := range []Level{None, Patch, Minor, Major} {
		n := v.Raise(l)
		got = append(got, n.String())
		if Between(v, n) != l {
			t.Errorf("between %v and %v: %v", v, n, Between(v, n))
		}
	}
	if !slices.Equal(got, []string{"1.2.3", "1.2.4", "1.3.0", "2.0.0"}) {
		t.Errorf("%v", got)
	}
}

func TestChannel(t *testing.T) {
	if c, n, ok := parse(t, "1.0.0-beta.12").Channel(); c != "beta" || n != 12 || !ok {
		t.Error(c, n, ok)
	}
	for _, s := range []string{"1.0.0", "1.0.0-beta", "1.0.0-beta.x", "1.0.0-a.1.2"} {
		if _, _, ok := parse(t, s).Channel(); ok {
			t.Errorf("%s has a channel", s)
		}
	}
}

func TestLevelText(t *testing.T) {
	var l Level
	if err := l.UnmarshalText([]byte("minor")); err != nil || l != Minor {
		t.Error(l, err)
	}
	if l.UnmarshalText([]byte("big")) == nil {
		t.Error("read a level that is none")
	}
}

func TestValidChannel(t *testing.T) {
	for s, want := range map[string]bool{"": true, "beta": true, "rc": true, "a.b": false, "1": false, "x y": false, "-a": false} {
		if ValidChannel(s) != want {
			t.Errorf("%q", s)
		}
	}
}
