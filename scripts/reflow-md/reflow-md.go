// Command reflow-md unwraps fixed-width hard-wrapped markdown so each paragraph,
// list item, and blockquote is a single physical line. Rendered/reading-mode viewers
// (Obsidian, GitHub preview) then soft-wrap the text themselves.
//
// It is deliberately NOT a full markdown reformatter: it only joins soft-wrapped
// continuation lines and otherwise leaves bytes untouched (frontmatter, headings,
// tables, blank lines, list markers, indentation). This keeps the diff minimal and the
// transform content-preserving (the word stream is unchanged) and idempotent.
//
// Usage (via the wrapper, which resolves paths and runs go from the scripts module):
//
//	scripts/reflow-md.sh [file|dir ...]   # default target: wiki/
//
// A directory argument is walked recursively for *.md files.
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	listItemRe = regexp.MustCompile(`^(\s*)([-*+]|\d+[.)])\s`)
	tableRowRe = regexp.MustCompile(`^\s*\|`)
	headingRe  = regexp.MustCompile(`^#{1,6}\s`)
	indentRe   = regexp.MustCompile(`^\s`)
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reflow-md <file|dir> ...")
		os.Exit(2)
	}
	var changed, scanned int
	for _, arg := range os.Args[1:] {
		info, err := os.Stat(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", arg, err)
			continue
		}
		if info.IsDir() {
			err = filepath.WalkDir(arg, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() || !strings.HasSuffix(p, ".md") {
					return nil
				}
				scanned++
				if reflowFile(p) {
					changed++
				}
				return nil
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "walk %s: %v\n", arg, err)
			}
		} else {
			scanned++
			if reflowFile(arg) {
				changed++
			}
		}
	}
	fmt.Printf("reflowed %d of %d file(s)\n", changed, scanned)
}

// reflowFile rewrites p in place if reflowing changes it. Returns true if changed.
func reflowFile(p string) bool {
	orig, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", p, err)
		return false
	}
	out := reflow(orig)
	if bytes.Equal(orig, out) {
		return false
	}
	if err := os.WriteFile(p, out, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", p, err)
		return false
	}
	fmt.Printf("reflowed %s\n", p)
	return true
}

func reflow(src []byte) []byte {
	hadFinalNewline := bytes.HasSuffix(src, []byte("\n"))
	lines := strings.Split(strings.TrimSuffix(string(src), "\n"), "\n")

	var out []string
	var pending strings.Builder // current logical line being accumulated
	have := false               // pending holds content to flush

	flush := func() {
		if have {
			out = append(out, pending.String())
			pending.Reset()
			have = false
		}
	}

	inFrontmatter := false
	for i, line := range lines {
		// Leading YAML frontmatter: copy the --- ... --- block verbatim.
		if i == 0 && line == "---" {
			inFrontmatter = true
			out = append(out, line)
			continue
		}
		if inFrontmatter {
			out = append(out, line)
			if line == "---" {
				inFrontmatter = false
			}
			continue
		}

		switch {
		case strings.TrimSpace(line) == "": // blank line = block boundary
			flush()
			out = append(out, line)

		case headingRe.MatchString(line) || tableRowRe.MatchString(line):
			// Standalone lines that must never be joined.
			flush()
			out = append(out, line)

		case strings.HasPrefix(strings.TrimSpace(line), ">"): // blockquote
			content := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ">"))
			if have && strings.HasPrefix(pending.String(), "> ") {
				if content != "" {
					pending.WriteString(" ")
					pending.WriteString(content)
				}
			} else {
				flush()
				pending.WriteString("> ")
				pending.WriteString(content)
				have = true
			}

		case listItemRe.MatchString(line): // new list item
			flush()
			pending.WriteString(strings.TrimRight(line, " \t"))
			have = true

		case indentRe.MatchString(line) && have:
			// Indented continuation of the current paragraph/list item.
			pending.WriteString(" ")
			pending.WriteString(strings.TrimSpace(line))

		default:
			// Start of, or continuation of, a plain paragraph.
			if have && !strings.HasPrefix(pending.String(), "> ") {
				pending.WriteString(" ")
				pending.WriteString(strings.TrimSpace(line))
			} else {
				flush()
				pending.WriteString(strings.TrimRight(line, " \t"))
				have = true
			}
		}
	}
	flush()

	result := strings.Join(out, "\n")
	if hadFinalNewline {
		result += "\n"
	}
	return []byte(result)
}
