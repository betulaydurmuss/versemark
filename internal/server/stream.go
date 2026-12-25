package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// stream sends the state of the repository whenever it changes, at most four times a
// second, plus a heartbeat comment.
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	changes, cancel := s.opt.Live.Subscribe()
	defer cancel()
	if err := sse(w, "hello", s.state()); err != nil {
		return
	}
	fl.Flush()
	beat := time.NewTicker(s.opt.Heartbeat)
	defer beat.Stop()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	dirty := false
	for {
		select {
		case <-r.Context().Done():
			return
		case <-beat.C:
			if _, err := fmt.Fprint(w, ": beat\n\n"); err != nil {
				return
			}
			fl.Flush()
		case <-changes:
			dirty = true
		case <-tick.C:
			if !dirty {
				continue
			}
			dirty = false
			if err := sse(w, "change", s.state()); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

func sse(w http.ResponseWriter, event string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	return err
}
