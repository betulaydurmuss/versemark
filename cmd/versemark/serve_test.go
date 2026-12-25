package main

import "testing"

func TestServeRefuses(t *testing.T) {
	try(t, t.TempDir(), []use{
		{"serve -addr 0.0.0.0:0", 1, "refusing to listen"},
		{"serve -addr 0.0.0.0:0 -listen-any -token=", 1, "needs -token"},
		{"serve -watch 1ms", 1, "at least 100ms"},
		{"serve -log-level loud", 1, "log level"},
		{"serve -addr 127.0.0.1:0 DIR/gone", 1, "gone"},
	})
}

func TestListen(t *testing.T) {
	for addr, ok := range map[string]bool{"127.0.0.1:1": true, "[::1]:1": true, "localhost:1": true, "0.0.0.0:1": false, "192.0.2.1:1": false, "nothing": false} {
		if err := checkListen(addr, false); (err == nil) != ok {
			t.Errorf("%s: %v", addr, err)
		}
	}
	if checkListen("0.0.0.0:1", true) != nil {
		t.Error("-listen-any permits it")
	}
	if u := panelURL("127.0.0.1:1", "a b"); u != "http://127.0.0.1:1/?token=a+b" {
		t.Error(u)
	}
}
