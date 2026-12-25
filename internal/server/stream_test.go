package server

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/betulaydurmuss/versemark/internal/project"
)

func TestStream(t *testing.T) {
	var live *project.Live
	srv := httptest.NewServer(newServer(t, func(o *Options) { live, o.Heartbeat = o.Live, 20*time.Millisecond }))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	wait := func(prefix string) string {
		for lines.Scan() {
			if strings.HasPrefix(lines.Text(), prefix) {
				return lines.Text()
			}
		}
		t.Fatalf("no %q: %v", prefix, lines.Err())
		return ""
	}
	wait("event: hello")
	wait(": beat")
	p, _, _ := live.Now()
	if err := os.WriteFile(filepath.Join(p.Dir, "CHANGELOG.md"), []byte("# Ours\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	live.Refresh()
	wait("event: change")
	if d := wait("data: "); !strings.Contains(d, `"count":2`) {
		t.Error(d)
	}
}
