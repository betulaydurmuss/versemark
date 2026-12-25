// Package report writes results as a table for the terminal, as JSON, or
// as Markdown for a ticket.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Formats.
const (
	Table    = "table"
	JSON     = "json"
	Markdown = "markdown"
)

// CheckFormat reports a format there is not.
func CheckFormat(f string) error {
	if !slices.Contains([]string{Table, JSON, Markdown}, f) {
		return fmt.Errorf("format %q is not table, json or markdown", f)
	}
	return nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

var mdSpecial = strings.NewReplacer(`\`, `\\`, "|", `\|`, "*", `\*`, "_", `\_`, "`", "\\`", "[", `\[`, "]", `\]`, "<", "&lt;", ">", "&gt;", "#", `\#`, "\n", " ")

// md escapes text of commits for a Markdown document.
func md(s string) string { return mdSpecial.Replace(s) }

// plain keeps text of commits on its line and away from the controls of
// the terminal.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f || r >= 0x80 && r < 0xa0 {
			return ' '
		}
		return r
	}, s)
}

// table writes rows under a header, aligned for the terminal or as a
// Markdown table with its cells escaped.
func table(b *strings.Builder, format string, head []string, rows [][]string) {
	if format == Markdown {
		b.WriteString("| " + strings.Join(head, " | ") + " |\n|" + strings.Repeat("---|", len(head)) + "\n")
		for _, r := range rows {
			for _, c := range r {
				b.WriteString("| " + md(c) + " ")
			}
			b.WriteString("|\n")
		}
		return
	}
	tw := tabwriter.NewWriter(b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, strings.ToUpper(strings.Join(head, "\t")))
	for _, r := range rows {
		for i, c := range r {
			if i > 0 {
				fmt.Fprint(tw, "\t")
			}
			fmt.Fprint(tw, plain(c))
		}
		fmt.Fprintln(tw)
	}
	_ = tw.Flush() // a strings.Builder takes everything
}

func heading(b *strings.Builder, format string, level int, text string) {
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	if format == Markdown {
		b.WriteString(strings.Repeat("#", level) + " " + md(text) + "\n\n")
		return
	}
	b.WriteString(plain(text) + "\n")
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

func finish(w io.Writer, b *strings.Builder) error {
	_, err := io.WriteString(w, b.String())
	return err
}
