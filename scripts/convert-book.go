// Command convert-book turns a downloaded book file into markdown under raw/<slug>/.
//
// Generic over the formats markitdown understands. The interesting case is Calibre's
// .htmlz, which is a zip of index.html + images/; we extract it first, then convert the
// inner HTML. Other formats (.epub, .pdf, .html) are fed to markitdown directly.
//
// The actual document -> markdown conversion is still done by markitdown (a Python
// library with a CLI). This Go program orchestrates everything around it — extracting
// the htmlz, invoking the markitdown CLI in .venv, splitting into per-chapter files, and
// copying images — and is the part covered by unit tests (see convert-book_test.go).
//
// Faithful by design: markitdown keeps each <img>'s alt text and the prose around it, so
// images carry their own description. We copy the image bytes but never AI-caption them.
//
// Usage:
//
//	convert-book --source <path> --slug <slug> [--single] [--repo-root <dir>]
//
// --source may be absolute or relative; a relative path is tried against the CWD first, then
// against --repo-root (so paths like "inbox/clip.md" work even though the shell wrapper runs
// this program from scripts/).
package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func logf(format string, args ...any) {
	fmt.Printf(format+"\n", args...)
}

// ---- pure, tested helpers -------------------------------------------------

var (
	headingRE    = regexp.MustCompile(`^(#{1,6})\s+\S`)
	nonSlugRE    = regexp.MustCompile(`[^\w\s-]`)
	slugSepRE    = regexp.MustCompile(`[\s_]+`)
	slugDashesRE = regexp.MustCompile(`-+`)
)

func slugify(text string) string {
	s := nonSlugRE.ReplaceAllString(strings.ToLower(strings.TrimSpace(text)), "")
	s = slugSepRE.ReplaceAllString(s, "-")
	s = slugDashesRE.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// splitLines mirrors Python's str.splitlines(): normalise line endings, split on \n,
// and drop a single trailing empty element from a final newline.
func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

// chooseSplitLevel picks the shallowest ATX heading level that occurs more than once.
//
// Books mark chapters with their shallowest *repeated* heading. Often that's H1, but
// some (e.g. an ebook with a single H1 title and H2 chapters) would collapse into one
// file if we hard-coded H1 — so we look for the shallowest level seen at least twice.
// ok is false when no level repeats (0/1 headings), i.e. there's nothing to split on.
func chooseSplitLevel(lines []string) (level int, counts map[int]int, ok bool) {
	counts = map[int]int{}
	for _, line := range lines {
		if m := headingRE.FindStringSubmatch(line); m != nil {
			counts[len(m[1])]++
		}
	}
	levels := make([]int, 0, len(counts))
	for l := range counts {
		levels = append(levels, l)
	}
	sort.Ints(levels)
	for _, l := range levels {
		if counts[l] >= 2 {
			return l, counts, true
		}
	}
	return 0, counts, false
}

type chapter struct {
	title string
	body  string
}

// chaptersFromLines splits already-tokenised lines on exactly `level` hashes. Deeper
// headings (sub-sections) stay inside their chapter's body. Whitespace-only chunks are
// dropped (e.g. blank preamble before the first heading); a heading with no body is kept
// as a short chapter.
func chaptersFromLines(lines []string, level int) []chapter {
	splitRE := regexp.MustCompile(fmt.Sprintf(`^#{%d}\s+\S`, level))
	titleRE := regexp.MustCompile(fmt.Sprintf(`^#{%d}\s+(.*)`, level))

	var chunks [][]string
	var current []string
	for _, line := range lines {
		if splitRE.MatchString(line) {
			if current != nil {
				chunks = append(chunks, current)
			}
			current = []string{line}
		} else {
			current = append(current, line) // preamble before the first heading, or body
		}
	}
	if current != nil {
		chunks = append(chunks, current)
	}

	var out []chapter
	for _, chunk := range chunks {
		body := strings.TrimSpace(strings.Join(chunk, "\n"))
		if body == "" {
			continue
		}
		title := "front-matter"
		if m := titleRE.FindStringSubmatch(chunk[0]); m != nil {
			title = strings.TrimSpace(m[1])
		}
		if title == "" {
			title = "section"
		}
		out = append(out, chapter{title: title, body: body + "\n"})
	}
	return out
}

// splitIntoChapters splits markdown on the shallowest repeated heading level. Returns
// nil when there's nothing to split on, so the caller falls back to a single file.
func splitIntoChapters(markdown string) []chapter {
	lines := splitLines(markdown)
	level, _, ok := chooseSplitLevel(lines)
	if !ok {
		return nil
	}
	return chaptersFromLines(lines, level)
}

// numberedChapterRE matches an H2 heading that markitdown rendered as a bare number +
// title (the ebook's "Chapter" label was dropped), e.g. "## 2 A TALE OF TWO VALUES".
var numberedChapterRE = regexp.MustCompile(`^## (\d+)\s+(.+)$`)

// titleSmallWords are lowercased in Title Case unless first or after clause punctuation.
var titleSmallWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "nor": true,
	"but": true, "of": true, "to": true, "in": true, "on": true, "at": true,
	"by": true, "for": true, "as": true, "with": true, "from": true,
}

// titleAcronyms are kept upper-case in Title Case (the all-caps source can't otherwise tell
// an acronym from a normal word). Conservative, extend as needed.
var titleAcronyms = map[string]bool{
	"SRP": true, "OCP": true, "LSP": true, "ISP": true, "DIP": true, "API": true,
	"HTTP": true, "SQL": true, "HTML": true, "CSS": true, "JSON": true, "XML": true,
	"UI": true, "IO": true, "REST": true, "TDD": true, "DRY": true, "ORM": true,
	"GUI": true, "MVC": true, "SOA": true, "DCI": true, "BCE": true,
}

// titleCaseWord title-cases a single (possibly hyphenated) word, preserving acronyms.
func titleCaseWord(word string, forceCap bool) string {
	if word == "" {
		return word
	}
	if strings.Contains(word, "-") {
		parts := strings.Split(word, "-")
		for i, p := range parts {
			parts[i] = titleCaseWord(p, true) // each hyphen segment is capitalised
		}
		return strings.Join(parts, "-")
	}
	// split trailing punctuation (?, :, ., ,) so "ARCHITECTURE?" keys on "ARCHITECTURE"
	core := strings.TrimRight(word, "?:.,;!")
	suffix := word[len(core):]
	if titleAcronyms[strings.ToUpper(core)] {
		return strings.ToUpper(core) + suffix
	}
	lower := strings.ToLower(core)
	if !forceCap && titleSmallWords[lower] {
		return lower + suffix
	}
	r := []rune(lower)
	if len(r) == 0 {
		return word
	}
	return strings.ToUpper(string(r[0])) + string(r[1:]) + suffix
}

// titleCase converts an ALL-CAPS heading title to readable Title Case: small words lower
// (unless first / after a clause break), acronyms preserved, and a leading internal colon
// turned into an em-dash ("SRP: THE ..." -> "SRP — The ...").
func titleCase(title string) string {
	title = strings.Replace(title, ": ", " — ", 1)
	words := strings.Fields(title)
	forceNext := true // first word is always capitalised
	for i, w := range words {
		words[i] = titleCaseWord(w, forceNext)
		// capitalise the word after a clause break (— : –) too
		forceNext = strings.HasSuffix(w, "—") || strings.HasSuffix(w, ":") ||
			strings.HasSuffix(w, "–") || w == "—"
	}
	return strings.Join(words, " ")
}

// restoreChapterHeadings rewrites bare numbered H2 chapter headings to
// "## Chapter N: <Title Case>". Returns the new markdown and the count rewritten. Only H2
// headings of the form "## <digits> <text>" are touched; parts ("## I ..."), the appendix
// ("## A ..."), front matter, and sub-sections (H3+) are left alone.
func restoreChapterHeadings(markdown string) (string, int) {
	lines := splitLines(markdown)
	n := 0
	for i, line := range lines {
		if m := numberedChapterRE.FindStringSubmatch(line); m != nil {
			lines[i] = fmt.Sprintf("## Chapter %s: %s", m[1], titleCase(m[2]))
			n++
		}
	}
	return strings.Join(lines, "\n") + "\n", n
}

var chapterLineRE = regexp.MustCompile(`^Chapter \d+\s*$`)

// splitOnChapterLines splits markdown on standalone "Chapter N" lines. It's a fallback for
// ebooks (notably some Calibre .htmlz) whose conversion strips every markdown heading but
// whose chapter bodies still open with a bare "Chapter N" line. The text before the first
// marker becomes a front-matter chunk. Returns nil if fewer than two markers exist (nothing
// reliable to split on). Whitespace-only chunks are dropped.
func splitOnChapterLines(lines []string) []chapter {
	markers := 0
	for _, l := range lines {
		if chapterLineRE.MatchString(l) {
			markers++
		}
	}
	if markers < 2 {
		return nil
	}

	var chunks [][]string
	var current []string
	for _, l := range lines {
		if chapterLineRE.MatchString(l) {
			if current != nil {
				chunks = append(chunks, current)
			}
			current = []string{l}
		} else {
			current = append(current, l)
		}
	}
	if current != nil {
		chunks = append(chunks, current)
	}

	var out []chapter
	for _, chunk := range chunks {
		body := strings.TrimSpace(strings.Join(chunk, "\n"))
		if body == "" {
			continue
		}
		title := "front-matter"
		if chapterLineRE.MatchString(chunk[0]) {
			title = chunk[0] // e.g. "Chapter 4"; append the title line that follows it
			for _, l := range chunk[1:] {
				if strings.TrimSpace(l) != "" {
					title = chunk[0] + ": " + strings.TrimSpace(l)
					break
				}
			}
		}
		out = append(out, chapter{title: title, body: body + "\n"})
	}
	return out
}

// ---- I/O orchestration ----------------------------------------------------

func findRepoRoot(start string) string {
	dir := start
	for {
		if fi, err := os.Stat(filepath.Join(dir, ".git")); err == nil && fi.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return start // no .git found; fall back to where we started
		}
		dir = parent
	}
}

// findIndexHTML locates the main HTML file inside an extracted .htmlz.
func findIndexHTML(root string) (string, error) {
	preferred := filepath.Join(root, "index.html")
	if _, err := os.Stat(preferred); err == nil {
		return preferred, nil
	}
	var htmls []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".html", ".xhtml":
			htmls = append(htmls, path)
		}
		return nil
	})
	if len(htmls) == 0 {
		return "", fmt.Errorf("no .html/.xhtml found under %s", root)
	}
	// Pick the largest — for Calibre htmlz the whole book is one big file.
	largest, largestSize := htmls[0], int64(-1)
	for _, h := range htmls {
		if fi, err := os.Stat(h); err == nil && fi.Size() > largestSize {
			largest, largestSize = h, fi.Size()
		}
	}
	return largest, nil
}

// unzip extracts a zip archive into dest, guarding against path traversal (zip slip).
func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		target := filepath.Join(dest, f.Name)
		if !strings.HasPrefix(target, filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe path in zip: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			rc.Close()
			return err
		}
		if _, err := io.Copy(out, rc); err != nil {
			rc.Close()
			out.Close()
			return err
		}
		rc.Close()
		out.Close()
	}
	return nil
}

func copyDir(src, dest string) (int, error) {
	count := 0
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		if _, err := io.Copy(out, in); err != nil {
			return err
		}
		count++
		return nil
	})
	return count, err
}

// runMarkitdown invokes the markitdown CLI in the repo's venv on a single file.
func runMarkitdown(repoRoot, inputPath string) (string, error) {
	bin := filepath.Join(repoRoot, ".venv", "bin", "markitdown")
	if _, err := os.Stat(bin); err != nil {
		return "", fmt.Errorf("markitdown not found at %s (run scripts/setup.sh)", bin)
	}
	cmd := exec.Command(bin, inputPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return "", fmt.Errorf("%w: %s", err, msg)
		}
		return "", err
	}
	return stdout.String(), nil
}

func clearGeneratedMarkdown(dest string) {
	matches, _ := filepath.Glob(filepath.Join(dest, "*.md"))
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

// kindDir maps a --kind value to its raw/ subdirectory. The keys are the only
// accepted --kind values; the values are the typed folders under raw/.
var kindDir = map[string]string{
	"book":    "books",
	"article": "articles",
	"video":   "videos",
	"paper":   "papers",
}

// singleName is the filename used when a source is written as one file (either
// --single, a passthrough .md/.txt clip, or the no-headings fallback). Named per
// kind so a clip lands at raw/articles/<slug>/article.md, a transcript at
// raw/videos/<slug>/transcript.md, etc.
var singleName = map[string]string{
	"book":    "book.md",
	"article": "article.md",
	"video":   "transcript.md",
	"paper":   "paper.md",
}

func main() {
	os.Exit(run())
}

func run() int {
	var source, slug, repoRoot, kind string
	var single, chapterPrefix, chapterLines bool
	flag.StringVar(&source, "source", "", "path to the source file (.htmlz/.epub/.pdf/.html/.md/.txt)")
	flag.StringVar(&slug, "slug", "", "source slug, e.g. effective-em -> raw/books/effective-em/")
	flag.StringVar(&kind, "kind", "book", "source kind: book|article|video|paper -> raw/<kind>s/<slug>/")
	flag.BoolVar(&single, "single", false, "write one file instead of per-chapter files")
	flag.BoolVar(&chapterPrefix, "chapter-prefix", false,
		"restore 'Chapter N:' on numbered H2 headings and Title-Case them (off by default; "+
			"opt-in for books like Clean Architecture whose ebook drops the 'Chapter' label)")
	flag.BoolVar(&chapterLines, "chapter-lines", false,
		"when no markdown headings survive conversion, split on standalone \"Chapter N\" lines "+
			"(off by default; opt-in fallback for ebooks whose headings are stripped)")
	flag.StringVar(&repoRoot, "repo-root", "", "repo root (default: walk up from CWD to find .git)")
	flag.Parse()

	if source == "" || slug == "" {
		logf("ERROR: --source and --slug are required")
		return 2
	}
	dir, ok := kindDir[kind]
	if !ok {
		logf("ERROR: --kind must be one of book|article|video|paper (got %q)", kind)
		return 2
	}
	if repoRoot == "" {
		cwd, _ := os.Getwd()
		repoRoot = findRepoRoot(cwd)
	}

	if strings.HasPrefix(source, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			source = filepath.Join(home, source[2:])
		}
	}
	// A relative --source is resolved against the CWD first, then against repoRoot. The
	// shell wrapper runs this program from scripts/ (so CWD-relative paths break), but
	// callers naturally type paths relative to the repo root (where inbox/ lives) — so
	// fall back to repoRoot before giving up.
	if _, err := os.Stat(source); err != nil {
		if !filepath.IsAbs(source) {
			if alt := filepath.Join(repoRoot, source); alt != source {
				if _, err2 := os.Stat(alt); err2 == nil {
					source = alt
				}
			}
		}
	}
	if _, err := os.Stat(source); err != nil {
		logf("ERROR: source not found: %s", source)
		return 1
	}

	slug = slugify(slug)
	dest := filepath.Join(repoRoot, "raw", dir, slug)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		logf("ERROR: %v", err)
		return 1
	}

	ext := strings.ToLower(filepath.Ext(source))
	inputPath := source
	imagesSrc := ""
	var tmpdir string
	passthrough := false

	switch ext {
	case ".htmlz":
		var err error
		tmpdir, err = os.MkdirTemp("", "htmlz-")
		if err != nil {
			logf("ERROR: %v", err)
			return 1
		}
		defer os.RemoveAll(tmpdir)
		logf("==> Extracting %s -> %s", filepath.Base(source), tmpdir)
		if err := unzip(source, tmpdir); err != nil {
			logf("ERROR: extracting htmlz: %v", err)
			return 1
		}
		inputPath, err = findIndexHTML(tmpdir)
		if err != nil {
			logf("ERROR: %v", err)
			return 1
		}
		if cand := filepath.Join(filepath.Dir(inputPath), "images"); isDir(cand) {
			imagesSrc = cand
		}
	case ".epub", ".pdf", ".html", ".xhtml", ".htm":
		inputPath = source
		if ext == ".html" || ext == ".xhtml" || ext == ".htm" {
			if cand := filepath.Join(filepath.Dir(source), "images"); isDir(cand) {
				imagesSrc = cand
			}
		}
	case ".md", ".markdown", ".txt":
		// Already markdown/text (e.g. an Obsidian Web Clipper export or a pasted
		// transcript). Copy it through verbatim — no markitdown, no chapter split.
		inputPath = source
		passthrough = true
		if cand := filepath.Join(filepath.Dir(source), "images"); isDir(cand) {
			imagesSrc = cand
		}
	default:
		logf("ERROR: unsupported extension '%s'. Supported: .htmlz .epub .pdf .html .md .txt", ext)
		return 1
	}

	var markdown string
	var err error
	if passthrough {
		logf("==> Copying %s (already markdown/text)", filepath.Base(inputPath))
		b, rerr := os.ReadFile(inputPath)
		if rerr != nil {
			logf("ERROR: reading %s: %v", inputPath, rerr)
			return 1
		}
		markdown = string(b)
	} else {
		logf("==> Converting %s via markitdown", filepath.Base(inputPath))
		markdown, err = runMarkitdown(repoRoot, inputPath)
		if err != nil {
			logf("ERROR: markitdown conversion failed: %v", err)
			return 1
		}
	}
	if strings.TrimSpace(markdown) == "" {
		logf("ERROR: conversion produced empty markdown")
		return 1
	}

	if chapterPrefix {
		n := 0
		markdown, n = restoreChapterHeadings(markdown)
		logf("==> Restored 'Chapter N:' on %d numbered heading(s)", n)
	}

	// Copy images so the relative ![alt](images/...) links keep resolving next to the
	// chapter files. Each chapter md lives in raw/<slug>/ alongside images/.
	imgCount := 0
	if imagesSrc != "" {
		imagesDest := filepath.Join(dest, "images")
		_ = os.RemoveAll(imagesDest)
		if err := os.MkdirAll(imagesDest, 0o755); err != nil {
			logf("ERROR: %v", err)
			return 1
		}
		imgCount, err = copyDir(imagesSrc, imagesDest)
		if err != nil {
			logf("ERROR: copying images: %v", err)
			return 1
		}
		logf("==> Copied %d image(s) -> %s", imgCount, imagesDest)
	}

	clearGeneratedMarkdown(dest)

	out := singleName[kind]
	filesWritten := 0
	switch {
	case single || passthrough:
		if err := os.WriteFile(filepath.Join(dest, out), []byte(strings.TrimRight(markdown, "\n")+"\n"), 0o644); err != nil {
			logf("ERROR: %v", err)
			return 1
		}
		filesWritten = 1
		logf("==> Wrote raw/%s/%s/%s", dir, slug, out)
	default:
		lines := splitLines(markdown)
		var chapters []chapter
		if level, counts, ok := chooseSplitLevel(lines); ok {
			logf("==> Splitting on H%d headings (%d found); levels present: %s", level, counts[level], levelHistogram(counts))
			chapters = chaptersFromLines(lines, level)
		} else if chapterLines {
			if chs := splitOnChapterLines(lines); len(chs) >= 2 {
				logf("==> No markdown headings; splitting on %d standalone \"Chapter N\" line(s)", len(chs)-1)
				chapters = chs
			}
		}
		if chapters == nil {
			logf("WARN: no headings found to split on; writing single %s instead", out)
			if err := os.WriteFile(filepath.Join(dest, out), []byte(strings.TrimRight(markdown, "\n")+"\n"), 0o644); err != nil {
				logf("ERROR: %v", err)
				return 1
			}
			filesWritten = 1
		} else {
			width := len(fmt.Sprintf("%d", len(chapters)))
			if width < 2 {
				width = 2
			}
			for i, ch := range chapters {
				name := fmt.Sprintf("ch%0*d.md", width, i+1)
				if err := os.WriteFile(filepath.Join(dest, name), []byte(ch.body), 0o644); err != nil {
					logf("ERROR: %v", err)
					return 1
				}
			}
			filesWritten = len(chapters)
			logf("==> Wrote %d chapter file(s) to raw/%s/%s/", filesWritten, dir, slug)
		}
	}

	logf("==> Done: %d markdown file(s), %d image(s), slug='%s'", filesWritten, imgCount, slug)
	return 0
}

func levelHistogram(counts map[int]int) string {
	levels := make([]int, 0, len(counts))
	for l := range counts {
		levels = append(levels, l)
	}
	sort.Ints(levels)
	parts := make([]string, 0, len(levels))
	for _, l := range levels {
		parts = append(parts, fmt.Sprintf("H%d×%d", l, counts[l]))
	}
	return strings.Join(parts, ", ")
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}
