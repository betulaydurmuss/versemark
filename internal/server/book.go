package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/betulaydurmuss/versemark/internal/changelog"
	"github.com/betulaydurmuss/versemark/internal/history"
	"github.com/betulaydurmuss/versemark/internal/lint"
	"github.com/betulaydurmuss/versemark/internal/project"
	"github.com/betulaydurmuss/versemark/internal/semver"
)

// chapter is a release in a list. Chapters count from the first release,
// the one that is still open comes last.
type chapter struct {
	Chapter  int            `json:"chapter"`
	Tag      string         `json:"tag"` // empty for the open one
	Previous string         `json:"previous,omitempty"`
	Date     time.Time      `json:"date"`
	Commits  int            `json:"commits"`
	Counts   map[string]int `json:"counts"`
	Level    semver.Level   `json:"level"`
	Step     semver.Level   `json:"step"` // what the number really rose by
	Verdict  string         `json:"verdict,omitempty"`
	Expected string         `json:"expected,omitempty"`
}

// verse is a commit with its place in the book.
type verse struct {
	history.Change
	Chapter  int            `json:"chapter"`
	Verse    int            `json:"verse"`
	Tag      string         `json:"tag,omitempty"`
	Problems []lint.Problem `json:"problems"`
	Better   string         `json:"better,omitempty"`
}

func chapterOf(h *history.History, i int) chapter {
	r := h.Releases[i]
	c := chapter{Chapter: len(h.Releases) - i, Tag: r.Tag, Previous: r.Previous, Date: r.Date, Commits: len(r.Changes), Counts: counts(r.Changes),
		Level: r.Level, Verdict: r.Verdict, Expected: r.Expected}
	if i+1 < len(h.Releases) {
		c.Step = semver.Between(h.Releases[i+1].Version, r.Version)
	}
	return c
}

func counts(cs []history.Change) map[string]int {
	out := map[string]int{}
	for _, c := range cs {
		out[c.Level.String()]++
	}
	return out
}

func (s *Server) releases(w http.ResponseWriter, _ *http.Request) {
	h := s.now().History
	out := []chapter{}
	for i := range h.Releases {
		out = append(out, chapterOf(h, i))
	}
	writeJSON(w, http.StatusOK, struct {
		Releases []chapter    `json:"releases"`
		Next     history.Next `json:"next"`
	}{out, h.Next})
}

// verses numbers the changes of a chapter, oldest first.
func verses(p *project.Snapshot, h *history.History, i int) []verse {
	cs, tag, number := h.Unreleased, "", len(h.Releases)+1
	if i >= 0 {
		cs, tag, number = h.Releases[i].Changes, h.Releases[i].Tag, len(h.Releases)-i
	}
	out := make([]verse, 0, len(cs))
	for k, c := range cs {
		r := p.Check(c)
		out = append(out, verse{Change: c, Chapter: number, Verse: len(cs) - k, Tag: tag, Problems: r.Problems, Better: r.Suggestion})
	}
	return out
}

func (s *Server) release(w http.ResponseWriter, r *http.Request) {
	p := s.now()
	tag := r.URL.Query().Get("tag")
	for i, x := range p.History.Releases {
		if x.Tag != tag {
			continue
		}
		writeJSON(w, http.StatusOK, struct {
			chapter
			Verses   []verse             `json:"verses"`
			Sections []changelog.Section `json:"sections"`
			Notes    string              `json:"notes"`
		}{chapterOf(p.History, i), verses(p, p.History, i), changelog.Sections(p.Conf, x), changelog.Notes(p.Conf, p.Links(), x)})
		return
	}
	writeError(w, http.StatusNotFound, "no such release")
}

func (s *Server) next(w http.ResponseWriter, r *http.Request) {
	p := s.now()
	channel := r.URL.Query().Get("pre")
	if !semver.ValidChannel(channel) {
		writeError(w, http.StatusBadRequest, "a channel is a word such as beta")
		return
	}
	h := p.For(channel)
	out := struct {
		history.Next
		Verses   []verse             `json:"verses"`
		Sections []changelog.Section `json:"sections"`
		Notes    string              `json:"notes"`
	}{Next: h.Next, Verses: verses(p, h, -1), Sections: []changelog.Section{}}
	if up := h.Upcoming(time.Now()); up != nil {
		out.Sections = append(out.Sections, changelog.Sections(p.Conf, up)...)
		out.Notes = changelog.Notes(p.Conf, p.Links(), up)
	}
	writeJSON(w, http.StatusOK, out)
}

const pageSize = 100

// commits searches through all chapters, newest first.
func (s *Server) commits(w http.ResponseWriter, r *http.Request) {
	p, q := s.now(), r.URL.Query()
	from, err := strconv.Atoi(q.Get("from"))
	if q.Get("from") != "" && (err != nil || from < 0) {
		writeError(w, http.StatusBadRequest, "from is a number")
		return
	}
	text, kind, remarks := strings.ToLower(strings.TrimSpace(q.Get("q"))), q.Get("type"), q.Get("remarks") == "1"
	page, found := []verse{}, 0
	for i := -1; i < len(p.History.Releases); i++ {
		cs := p.History.Unreleased
		tag, number := "", len(p.History.Releases)+1
		if i >= 0 {
			cs, tag, number = p.History.Releases[i].Changes, p.History.Releases[i].Tag, len(p.History.Releases)-i
		}
		for k, c := range cs {
			if kind != "" && c.Message.Type != kind && (kind != "none" || c.Message.Type != "" || c.Merge) ||
				text != "" && !strings.Contains(strings.ToLower(c.Text+"\n"+c.Author+"\n"+c.Hash.String()), text) {
				continue
			}
			var res *lint.Result
			if remarks {
				if res = p.Check(c); len(res.Problems) == 0 {
					continue
				}
			}
			if found++; found <= from || len(page) == pageSize {
				continue
			}
			if res == nil {
				res = p.Check(c)
			}
			page = append(page, verse{Change: c, Chapter: number, Verse: len(cs) - k, Tag: tag, Problems: res.Problems, Better: res.Suggestion})
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Found   int     `json:"found"`
		Commits []verse `json:"commits"`
	}{found, page})
}

func (s *Server) changelog(w http.ResponseWriter, r *http.Request) {
	p := s.now()
	next := time.Time{}
	if r.URL.Query().Get("next") == "1" {
		next = time.Now()
	}
	text, added := changelog.Merge(p.Changelog, p.Conf, p.Links(), p.Releases(p.History, next))
	writeJSON(w, http.StatusOK, struct {
		File  string   `json:"file"`
		There bool     `json:"there"`
		Text  string   `json:"text"`
		Added []string `json:"added"`
	}{p.Conf.Changelog, p.Changelog != "", text, added})
}

const maxMessage = 64 << 10

// message checks a message and tells what it would do to the version.
func (s *Server) message(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMessage)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "send {\"text\": \"...\"} of at most 64 KiB")
		return
	}
	p := s.now()
	h := p.With(in.Text)
	writeJSON(w, http.StatusOK, struct {
		*lint.Result
		Level  semver.Level `json:"level"`
		Before history.Next `json:"before"`
		After  history.Next `json:"after"`
	}{lint.Check(p.Conf, in.Text), h.Unreleased[0].Level, p.History.Next, h.Next})
}
