package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/versemark/internal/demo"
	"github.com/betulaydurmuss/versemark/internal/project"
)

func newServer(t *testing.T, change func(*Options)) *Server {
	t.Helper()
	dir := t.TempDir()
	if err := demo.Write(dir); err != nil {
		t.Fatal(err)
	}
	live, err := project.Watch(dir, 1000)
	if err != nil {
		t.Fatal(err)
	}
	opt := Options{Live: live, Meta: Meta{Version: "test", Mode: "demo", Started: time.Now()}}
	if change != nil {
		change(&opt)
	}
	return New(opt)
}

func ask(t *testing.T, s *Server, method, path, body string, head ...string) (int, string) {
	t.Helper()
	r := httptest.NewRequest(method, "http://127.0.0.1"+path, strings.NewReader(body))
	for i := 0; i < len(head); i += 2 {
		if head[i] == "Host" {
			r.Host = head[i+1]
		}
		r.Header.Set(head[i], head[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestAnswers(t *testing.T) {
	s := newServer(t, nil)
	for _, x := range []struct {
		method, path, body string
		code               int
		want               []string
	}{
		{"GET", "/healthz", "", 200, []string{"ok"}},
		{"GET", "/", "", 200, []string{"<title>versemark</title>"}},
		{"GET", "/api/meta", "", 200, []string{`"mode":"demo"`, `"branch":"main"`, `"prefix":"v"`, `"count":1`}},
		{"GET", "/api/releases", "", 200, []string{`"chapter":9,"tag":"v1.2.1"`, `"verdict":"too small","expected":"v1.2.0"`, `"tag":"v2.0.0"`}},
		{"GET", "/api/release?tag=v1.0.0", "", 200, []string{`"step":"major"`, `"title":"Breaking changes"`, "multiply them by 28.35", `"verse":1`}},
		{"GET", "/api/release?tag=v9", "", 404, []string{"no such release"}},
		{"GET", "/api/next", "", 200, []string{`"tag":"v2.0.0"`, `"chapter":10`, "order numbers start at 1"}},
		{"GET", "/api/next?pre=beta", "", 200, []string{`"tag":"v2.0.0-beta.1"`}},
		{"GET", "/api/next?pre=a.b", "", 400, []string{"channel"}},
		{"GET", "/api/commits?q=KETTLE&type=fix", "", 200, []string{`"found":3`}},
		{"GET", "/api/commits?type=none", "", 200, []string{`"found":1`, "Fix typo"}},
		{"GET", "/api/commits?remarks=1", "", 200, []string{"breaking-lost", "full-stop"}},
		{"GET", "/api/commits?from=x", "", 400, []string{"number"}},
		{"GET", "/api/changelog", "", 200, []string{`"there":false`, `"added":["v0.1.0"`}},
		{"GET", "/api/changelog?next=1", "", 200, []string{`"v2.0.0"]`}},
		{"GET", "/api/rules", "", 200, []string{"no-type"}},
		{"POST", "/api/message", `{"text": "fixed: it"}`, 200, []string{"unknown-type", `"level":"none"`, `"after":`}},
		{"POST", "/api/message", `{"text": ""}`, 200, []string{"no-type"}},
		{"POST", "/api/message", `x`, 400, []string{"send"}},
		{"POST", "/api/message", `{"text": "` + strings.Repeat("x", maxMessage) + `"}`, 400, []string{"64 KiB"}},
		{"DELETE", "/api/rules", "", 405, nil},
	} {
		code, body := ask(t, s, x.method, x.path, x.body)
		if code != x.code {
			t.Errorf("%s %s: %d %.200s", x.method, x.path, code, body)
		}
		for _, w := range x.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s %s: no %s in %.900s", x.method, x.path, w, body)
			}
		}
	}
}

func TestPages(t *testing.T) {
	s := newServer(t, nil)
	all, rest := struct{ Commits []verse }{}, struct{ Commits []verse }{}
	_, a := ask(t, s, "GET", "/api/commits", "")
	_, b := ask(t, s, "GET", "/api/commits?from=5", "")
	if err := errors.Join(json.Unmarshal([]byte(a), &all), json.Unmarshal([]byte(b), &rest)); err != nil {
		t.Fatal(err)
	}
	if len(all.Commits)-len(rest.Commits) != 5 || all.Commits[5].Hash != rest.Commits[0].Hash {
		t.Errorf("%d and %d", len(all.Commits), len(rest.Commits))
	}
}

func TestGuard(t *testing.T) {
	open, closed := newServer(t, nil), newServer(t, func(o *Options) { o.Token = "tea" })
	for _, x := range []struct {
		s    *Server
		path string
		head []string
		want int
	}{
		{open, "/api/meta", nil, 200},
		{open, "/api/meta", []string{"Host", "localhost:8774"}, 200},
		{open, "/api/meta", []string{"Host", "[::1]:8774"}, 200},
		{open, "/api/meta", []string{"Host", "rebound.example.com"}, 403},
		{closed, "/api/meta", nil, 401},
		{closed, "/api/meta?token=coffee", nil, 401},
		{closed, "/api/meta?token=tea", nil, 200},
		{closed, "/api/meta", []string{"Authorization", "Bearer tea", "Host", "panel.example.com"}, 200},
		{closed, "/healthz", nil, 200},
	} {
		if code, body := ask(t, x.s, "GET", x.path, "", x.head...); code != x.want {
			t.Errorf("%s %v: %d %s", x.path, x.head, code, body)
		}
	}
	if code, _ := ask(t, open, "POST", "/api/message", `{"text": "x"}`, "Origin", "https://example.com"); code != http.StatusForbidden {
		t.Errorf("a foreign page got %d", code)
	}
}
