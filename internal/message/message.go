// Package message takes commit messages apart as Conventional Commits 1.0.0
// describes them.
package message

import (
	"regexp"
	"slices"
	"strings"
)

// Footer is a line such as "Refs: #12" at the end of a message.
type Footer struct {
	Token string `json:"token"`
	Value string `json:"value"`
}

// Message is a commit message in parts.
type Message struct {
	Header string `json:"header"`
	// Type is lower case; it is empty when the header is not conventional.
	Type        string   `json:"type"`
	Scope       string   `json:"scope,omitempty"`
	Description string   `json:"description"`
	Body        string   `json:"body,omitempty"`
	Footers     []Footer `json:"footers,omitempty"`
	// Breaking is set by a ! or a BREAKING CHANGE footer. Notes holds what
	// the footers say about it.
	Breaking bool     `json:"breaking"`
	Notes    []string `json:"notes,omitempty"`
	// Refs are issue numbers, Reverts the hashes of commits taken back.
	Refs    []string `json:"refs,omitempty"`
	Reverts []string `json:"reverts,omitempty"`
}

var (
	header    = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*)(?:\(([^()\r\n]+)\))?(!)?: +(\S.*)$`)
	footer    = regexp.MustCompile(`^(BREAKING CHANGE|[A-Za-z0-9][A-Za-z0-9-]*)(?:: | #)(.*)`)
	issue     = regexp.MustCompile(`(?:^|[\s(,])#(\d{1,9})\b`)
	hash      = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
	gitRevert = regexp.MustCompile(`^Revert "(.*)"$`)
	reverted  = regexp.MustCompile(`This reverts commit ([0-9a-f]{7,40})`)
)

// Clean drops comment lines and what follows the scissors line, as git does
// with a message written in an editor.
func Clean(s string) string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "# ") && strings.Contains(l, "- >8 -") {
			break
		}
		if !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return strings.Trim(strings.Join(out, "\n"), "\n")
}

// Parse takes a message apart. It never fails: a header that is not
// conventional leaves Type empty and is the description as a whole.
func Parse(s string) Message {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	head, rest, _ := strings.Cut(s, "\n")
	m := Message{Header: strings.TrimSpace(head)}
	m.Description = m.Header
	if x := header.FindStringSubmatch(m.Header); x != nil {
		m.Type, m.Scope, m.Breaking, m.Description = strings.ToLower(x[1]), strings.TrimSpace(x[2]), x[3] != "", x[4]
	} else if x := gitRevert.FindStringSubmatch(m.Header); x != nil {
		m.Type, m.Description = "revert", x[1]
	}
	m.Body, m.Footers = split(strings.Trim(rest, "\n"))
	for _, f := range m.Footers {
		switch strings.ToLower(f.Token) {
		case "breaking change", "breaking-change":
			m.Breaking = true
			m.Notes = append(m.Notes, f.Value)
		}
		if m.Type == "revert" && (strings.EqualFold(f.Token, "refs") || strings.EqualFold(f.Token, "reverts")) {
			m.Reverts = append(m.Reverts, hash.FindAllString(f.Value, -1)...)
		}
	}
	if m.Type == "revert" {
		for _, x := range reverted.FindAllStringSubmatch(rest, -1) {
			m.Reverts = append(m.Reverts, x[1])
		}
	}
	m.Refs = refs(m)
	return m
}

// split finds the footers: the last paragraphs from the first one that
// starts with a footer line.
func split(s string) (string, []Footer) {
	paras := strings.Split(s, "\n\n")
	at := len(paras)
	for at > 0 && footer.MatchString(strings.TrimLeft(paras[at-1], "\n")) {
		at--
	}
	// The text of a footer may go on over empty lines.
	for i, p := range paras[:at] {
		if x := footer.FindStringSubmatch(strings.TrimLeft(p, "\n")); x != nil && breakingToken(x[1]) {
			at = i
			break
		}
	}
	var out []Footer
	for _, l := range strings.Split(strings.Join(paras[at:], "\n\n"), "\n") {
		if x := footer.FindStringSubmatch(l); x != nil {
			value := x[2]
			if strings.HasPrefix(l[len(x[1]):], " #") {
				value = "#" + value
			}
			out = append(out, Footer{x[1], value})
		} else if len(out) > 0 {
			out[len(out)-1].Value += "\n" + l
		}
	}
	for i := range out {
		out[i].Value = strings.TrimSpace(out[i].Value)
	}
	return strings.TrimSpace(strings.Join(paras[:at], "\n\n")), out
}

func breakingToken(s string) bool { return s == "BREAKING CHANGE" || s == "BREAKING-CHANGE" }

func refs(m Message) []string {
	texts := []string{m.Description}
	for _, f := range m.Footers {
		if !breakingToken(f.Token) {
			texts = append(texts, f.Value)
		}
	}
	var out []string
	for _, t := range texts {
		for _, x := range issue.FindAllStringSubmatch(t, -1) {
			if !slices.Contains(out, x[1]) {
				out = append(out, x[1])
			}
		}
	}
	return out
}
