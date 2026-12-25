package lint

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/betulaydurmuss/versemark/internal/config"
	"github.com/betulaydurmuss/versemark/internal/message"
)

const maxBodyLine = 100

// Problem is something a rule found. Lines and columns count from 1, and
// columns count letters; To is the column after the last one.
type Problem struct {
	Code    string `json:"code"`
	Level   string `json:"level"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Line    int    `json:"line"`
	From    int    `json:"from"`
	To      int    `json:"to"`
}

// Result is what there is to say about a message.
type Result struct {
	Problems []Problem `json:"problems"`
	// Suggestion is a first line that would pass, where one can be made.
	Suggestion string          `json:"suggestion,omitempty"`
	Message    message.Message `json:"message"`
}

// Bad tells whether a problem is one that has to be mended.
func (r *Result) Bad() bool {
	return slices.ContainsFunc(r.Problems, func(p Problem) bool { return p.Level == Bad })
}

var (
	loose     = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*)(\([^()]*\))?(!)?:(\s*)(.*)$`)
	leftOver  = regexp.MustCompile(`^(fixup|squash|amend)! `)
	lostBreak = regexp.MustCompile(`(?i)^\W*breaking[ _-]?changes?\b`)
	written   = regexp.MustCompile(`^BREAKING[ -]CHANGE: `)
	merge     = regexp.MustCompile(`^(Merge (branch|pull request|remote-tracking branch|tag|commit) |Merge [0-9a-f]{7,40})`)
)

// vague are descriptions that fit any commit.
var vague = strings.Fields("bug bugs fix fixes stuff things update updates change changes wip misc cleanup typo test tests tweak tweaks improvements refactoring")

// other names people use for the usual types.
var aliases = map[string]string{
	"feature": "feat", "features": "feat", "add": "feat", "added": "feat", "adds": "feat", "new": "feat", "implement": "feat",
	"bug": "fix", "bugfix": "fix", "hotfix": "fix", "fixes": "fix", "fixed": "fix", "patch": "fix", "correct": "fix", "repair": "fix",
	"doc": "docs", "documentation": "docs", "tests": "test", "testing": "test", "performance": "perf", "optimize": "perf", "speed": "perf",
	"refactoring": "refactor", "rename": "refactor", "deps": "build", "bump": "build", "upgrade": "build", "cleanup": "chore", "misc": "chore", "remove": "refactor",
}

var pastWords = map[string]string{
	"added": "add", "adds": "add", "adding": "add", "fixed": "fix", "fixes": "fix", "fixing": "fix", "removed": "remove", "removes": "remove", "removing": "remove",
	"changed": "change", "changes": "change", "changing": "change", "updated": "update", "updates": "update", "updating": "update", "closed": "close", "closes": "close",
	"made": "make", "makes": "make", "making": "make", "moved": "move", "moves": "move", "moving": "move", "renamed": "rename", "renames": "rename",
	"improved": "improve", "improves": "improve", "improving": "improve", "allowed": "allow", "allows": "allow", "used": "use", "uses": "use", "using": "use",
	"implemented": "implement", "implements": "implement", "created": "create", "creates": "create", "dropped": "drop", "drops": "drop", "replaced": "replace", "replaces": "replace",
}

type checker struct {
	conf  *config.Config
	lines []string
	out   []Problem
}

func (c *checker) add(code string, line, from, to int, format string, args ...any) {
	r := rule(code)
	c.out = append(c.out, Problem{code, r.Level, r.Title, fmt.Sprintf(format, args...), line, from, max(to, from+1)})
}

// Check reads one message. Merges made by git are left alone.
func Check(conf *config.Config, text string) *Result {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	c := &checker{conf: conf, lines: strings.Split(text, "\n"), out: []Problem{}}
	r := &Result{Message: message.Parse(text)}
	if !merge.MatchString(text) {
		r.Suggestion = c.header(r.Message)
		c.body(r.Message)
	}
	slices.SortStableFunc(c.out, func(a, b Problem) int { return cmp.Or(a.Line-b.Line, a.From-b.From) })
	r.Problems = c.out
	if r.Suggestion == strings.TrimSpace(c.lines[0]) {
		r.Suggestion = ""
	}
	return r
}

func width(s string) int { return utf8.RuneCountInString(s) }

// header checks the first line and returns a better one if it can.
func (c *checker) header(m message.Message) string {
	h := c.lines[0]
	if x := leftOver.FindString(h); x != "" {
		c.add("left-over", 1, 1, width(x), "%q marks a commit for squashing", strings.TrimSpace(x))
		return ""
	}
	if strings.HasPrefix(h, `Revert "`) && m.Type == "revert" {
		return ""
	}
	x := loose.FindStringSubmatch(h)
	if x == nil {
		c.add("no-type", 1, 1, width(h)+1, "write it as type: description, with a type such as %s", c.types(3))
		return c.guess(h)
	}
	name, scope, bang, gap, desc := x[1], x[2], x[3], x[4], x[5]
	at := width(name+scope+bang) + 2 + width(gap)
	kind := strings.ToLower(name)
	switch t := c.conf.Type(kind); {
	case t == nil:
		c.add("unknown-type", 1, 1, width(name)+1, "%q is none of %s", name, c.types(len(c.conf.Types)))
		if a := aliases[kind]; c.conf.Type(a) != nil {
			kind = a
		} else {
			kind = ""
		}
	case kind != name:
		c.add("upper-type", 1, 1, width(name)+1, "write %q as %q", name, kind)
	}
	if gap == "" && desc != "" {
		c.add("no-space", 1, at-1, at, "put a space after the colon")
	}
	if inner := strings.Trim(scope, "() "); scope != "" && (inner == "" || len(c.conf.Scopes) > 0 && !slices.Contains(c.conf.Scopes, inner)) {
		if inner == "" {
			c.add("unknown-scope", 1, width(name)+1, width(name+scope)+1, "the brackets are empty")
			scope = ""
		} else {
			c.add("unknown-scope", 1, width(name)+2, width(name+scope), "%q is none of %s", inner, strings.Join(c.conf.Scopes, ", "))
		}
	}
	if strings.TrimSpace(desc) == "" {
		c.add("vague", 1, width(h), width(h)+1, "the description is missing")
		return ""
	}
	better := c.description(desc, at)
	if n := width(h); n > c.conf.MaxHeader {
		c.add("header-long", 1, c.conf.MaxHeader+1, n+1, "%d letters; %d are fine", n, c.conf.MaxHeader)
	}
	if better == "" || kind == "" {
		return ""
	}
	return kind + scope + bang + ": " + better
}

func (c *checker) types(n int) string {
	var out []string
	for _, t := range c.conf.Types[:min(n, len(c.conf.Types))] {
		out = append(out, t.Name)
	}
	return strings.Join(out, ", ")
}

// description checks what follows the type, which starts at a column.
func (c *checker) description(d string, at int) string {
	d = strings.TrimSpace(d)
	bare := strings.TrimRight(d, ".! ")
	if bare == "" || slices.Contains(vague, strings.ToLower(bare)) {
		c.add("vague", 1, at, at+width(d), "%q could stand on any commit", d)
		return ""
	}
	if strings.HasSuffix(d, ".") && !strings.HasSuffix(d, "..") {
		c.add("full-stop", 1, at+width(d)-1, at+width(d), "leave the full stop out")
		d = strings.TrimSuffix(d, ".")
	}
	word, rest, _ := strings.Cut(d, " ")
	if rs := []rune(word); unicode.IsUpper(rs[0]) && word == string(rs[:1])+strings.ToLower(string(rs[1:])) && len(rs) > 1 {
		c.add("capital", 1, at, at+1, "start with a small letter")
		word = strings.ToLower(word)
	}
	if to := pastWords[word]; to != "" && rest != "" {
		c.add("past-tense", 1, at, at+width(word), "write %q instead of %q", to, word)
		word = to
	}
	return strings.TrimSpace(word + " " + rest)
}

// guess makes a conventional line of one that is not, if its first word
// gives the type away.
func (c *checker) guess(h string) string {
	word, rest, _ := strings.Cut(strings.TrimSpace(h), " ")
	low := strings.ToLower(strings.Trim(word, "[]:"))
	base := low
	if to := pastWords[low]; to != "" {
		base = to
	}
	kind := aliases[low]
	if kind == "" {
		kind = aliases[base]
	}
	if c.conf.Type(base) != nil {
		kind = base
	}
	if c.conf.Type(kind) == nil || strings.TrimSpace(rest) == "" {
		return ""
	}
	if verb := slices.Contains([]string{"add", "implement", "remove", "rename", "bump", "upgrade", "correct", "repair"}, base); verb {
		rest = base + " " + rest
	}
	quiet := &checker{conf: c.conf}
	if d := quiet.description(rest, 1); d != "" {
		return kind + ": " + d
	}
	return ""
}

func (c *checker) body(m message.Message) {
	if len(c.lines) > 1 && strings.TrimSpace(c.lines[1]) != "" {
		c.add("no-blank-line", 2, 1, width(c.lines[1])+1, "leave a line empty after the first")
	}
	for i, l := range c.lines[1:] {
		if x := lostBreak.FindString(l); x != "" && !written.MatchString(l) {
			c.add("breaking-lost", i+2, 1, width(x)+1, "write it as BREAKING CHANGE: and what changed")
		}
		if n := width(l); n > maxBodyLine && strings.Contains(strings.TrimSpace(l), " ") && !strings.Contains(l, "://") {
			c.add("body-long", i+2, maxBodyLine+1, n+1, "%d letters; break lines before %d", n, maxBodyLine)
		}
	}
	if m.Type == "revert" && len(m.Reverts) == 0 {
		c.add("revert-blind", 1, 1, width(c.lines[0])+1, "add a line such as Refs: 676104e with the hash of the commit")
	}
	if m.Breaking && len(m.Notes) == 0 {
		c.add("breaking-silent", 1, 1, width(c.lines[0])+1, "say in a BREAKING CHANGE footer what others have to do")
	}
}
