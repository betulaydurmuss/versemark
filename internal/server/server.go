// Package server hosts the panel: a JSON API over one repository, a stream
// that says when it changed, and the embedded page. It writes nothing.
package server

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/lint"
	"github.com/betulaydurmuss/versemark/internal/project"
)

// Meta describes the running instance to the panel.
type Meta struct {
	Version string    `json:"version"`
	Started time.Time `json:"started"`
	Mode    string    `json:"mode"`
}

// Options configure New.
type Options struct {
	Live *project.Live
	Log  *slog.Logger
	// Token, when set, must accompany every API request as a bearer token
	// or a token query parameter.
	Token     string
	Meta      Meta
	Heartbeat time.Duration
}

// Server is an http.Handler.
type Server struct {
	opt  Options
	mux  *http.ServeMux
	site *http.CrossOriginProtection
}

// New wires the routes.
func New(opt Options) *Server {
	if opt.Heartbeat <= 0 {
		opt.Heartbeat = 15 * time.Second
	}
	if opt.Log == nil {
		opt.Log = slog.New(slog.DiscardHandler)
	}
	s := &Server{opt: opt, mux: http.NewServeMux(), site: http.NewCrossOriginProtection()}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	s.mux.Handle("GET /api/meta", s.guard(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, struct {
			Meta
			State  state          `json:"state"`
			Config *config.Config `json:"config"`
		}{s.opt.Meta, s.state(), s.now().Conf})
	}))
	s.mux.Handle("GET /api/releases", s.guard(s.releases))
	s.mux.Handle("GET /api/release", s.guard(s.release))
	s.mux.Handle("GET /api/next", s.guard(s.next))
	s.mux.Handle("GET /api/commits", s.guard(s.commits))
	s.mux.Handle("GET /api/changelog", s.guard(s.changelog))
	s.mux.Handle("POST /api/message", s.guard(s.message))
	s.mux.Handle("GET /api/rules", s.guard(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, lint.Rules)
	}))
	s.mux.Handle("GET /api/stream", s.guard(s.stream))
	s.mux.Handle("GET /", uiHandler())
	return s
}

// state is what the head of the page shows and what the stream sends.
type state struct {
	Name    string    `json:"name"`
	Branch  string    `json:"branch"`
	Web     string    `json:"web,omitempty"`
	Shallow bool      `json:"shallow"`
	Commits int       `json:"commits"`
	Read    time.Time `json:"read"`
	Count   int       `json:"count"`
	Error   string    `json:"error,omitempty"`
}

func (s *Server) state() state {
	p, n, msg := s.opt.Live.Now()
	return state{p.Name, p.Branch, p.Web, p.Shallow, p.Commits, p.Read, n, msg}
}

func (s *Server) now() *project.Snapshot {
	p, _, _ := s.opt.Live.Now()
	return p
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	start := time.Now()
	s.mux.ServeHTTP(w, r)
	if r.URL.Path != "/api/stream" {
		s.opt.Log.Debug("http", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	}
}

func (s *Server) guard(h http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.opt.Token != "" {
			got := r.URL.Query().Get("token")
			if v, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
				got = v
			}
			if subtle.ConstantTimeCompare([]byte(got), []byte(s.opt.Token)) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="versemark"`)
				writeError(w, http.StatusUnauthorized, "missing or wrong token")
				return
			}
		} else if !local(r.Host) {
			// Without a token only pages of this machine may ask: a name
			// that somebody else pointed at 127.0.0.1 is not one of them.
			writeError(w, http.StatusForbidden, "open the panel by its loopback address")
			return
		}
		if err := s.site.Check(r); err != nil {
			writeError(w, http.StatusForbidden, "requests of other sites are refused")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r)
	})
}

func local(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
