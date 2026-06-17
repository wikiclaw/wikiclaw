package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChooseSplitLevel(t *testing.T) {
	tests := []struct {
		name      string
		md        string
		wantLevel int
		wantOK    bool
	}{
		{
			name:      "H1 chapters (the classic case)",
			md:        "# One\nbody\n# Two\nbody\n# Three\n",
			wantLevel: 1,
			wantOK:    true,
		},
		{
			name:      "single H1 title, H2 chapters (Clean Architecture shape)",
			md:        "# Book Title\n## 1 Intro\na\n## 2 Next\nb\n### sub\nc\n",
			wantLevel: 2,
			wantOK:    true,
		},
		{
			name:      "no headings at all (Joy of Agility shape) -> fall back",
			md:        "just prose\nmore prose\n",
			wantLevel: 0,
			wantOK:    false,
		},
		{
			name:      "a single lone heading does not repeat -> fall back",
			md:        "# Only Heading\nbody only\n",
			wantLevel: 0,
			wantOK:    false,
		},
		{
			name:      "deeper levels present but H2 is shallowest repeated",
			md:        "## A\n### a1\n### a2\n## B\n### b1\n",
			wantLevel: 2,
			wantOK:    true,
		},
		{
			name:      "hashes not followed by space are not headings",
			md:        "#nothashtag\n#also #tags inline\nplain\n",
			wantLevel: 0,
			wantOK:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, _, ok := chooseSplitLevel(splitLines(tt.md))
			if level != tt.wantLevel || ok != tt.wantOK {
				t.Fatalf("got (level=%d, ok=%v), want (level=%d, ok=%v)", level, ok, tt.wantLevel, tt.wantOK)
			}
		})
	}
}

func TestSplitIntoChapters(t *testing.T) {
	t.Run("H1 chapters split one file each", func(t *testing.T) {
		chs := splitIntoChapters("# One\nalpha\n# Two\nbeta\n")
		if len(chs) != 2 {
			t.Fatalf("want 2 chapters, got %d", len(chs))
		}
		if chs[0].title != "One" || chs[1].title != "Two" {
			t.Fatalf("titles = %q, %q", chs[0].title, chs[1].title)
		}
		if !strings.Contains(chs[0].body, "alpha") || !strings.HasSuffix(chs[0].body, "\n") {
			t.Fatalf("body[0] = %q", chs[0].body)
		}
	})

	t.Run("preamble before first heading becomes front-matter", func(t *testing.T) {
		chs := splitIntoChapters("intro words\n# One\nx\n# Two\ny\n")
		if len(chs) != 3 {
			t.Fatalf("want 3 (front-matter + 2), got %d", len(chs))
		}
		if chs[0].title != "front-matter" || !strings.Contains(chs[0].body, "intro words") {
			t.Fatalf("front-matter chunk wrong: title=%q body=%q", chs[0].title, chs[0].body)
		}
	})

	t.Run("sub-sections stay inside their chapter", func(t *testing.T) {
		chs := splitIntoChapters("# Book\n## 1 A\ntext\n### deep\nmore\n## 2 B\ntail\n")
		// Splits on H2: front-matter (the H1 title) + two chapters.
		if len(chs) != 3 {
			t.Fatalf("want 3, got %d", len(chs))
		}
		if !strings.Contains(chs[1].body, "### deep") || !strings.Contains(chs[1].body, "more") {
			t.Fatalf("sub-section was not kept inside chapter 1: %q", chs[1].body)
		}
		if strings.Contains(chs[2].body, "### deep") {
			t.Fatalf("sub-section leaked into chapter 2: %q", chs[2].body)
		}
	})

	t.Run("whitespace-only preamble dropped; heading-only chunk kept", func(t *testing.T) {
		// Leading blank lines before the first heading produce no front-matter chunk
		// (needs >=2 headings so there is a level to split on at all).
		chs := splitIntoChapters("\n\n# Real\ncontent\n# Two\nx\n")
		if len(chs) != 2 || chs[0].title != "Real" || chs[1].title != "Two" {
			t.Fatalf("whitespace preamble should be dropped; want [Real Two], got %+v", chs)
		}
		// A heading with no body is still a (short) chapter — not dropped (Python parity).
		chs2 := splitIntoChapters("# Empty\n# Real\ncontent\n")
		if len(chs2) != 2 || chs2[0].title != "Empty" {
			t.Fatalf("heading-only chunk should be kept; want [Empty Real], got %+v", chs2)
		}
	})

	t.Run("no headings returns nil (caller writes single file)", func(t *testing.T) {
		if chs := splitIntoChapters("no headings here\n"); chs != nil {
			t.Fatalf("want nil, got %+v", chs)
		}
	})
}

// runArgs resets the global flag set and invokes run() as if from the CLI.
func runArgs(args ...string) int {
	flag.CommandLine = flag.NewFlagSet("convert-book", flag.ContinueOnError)
	os.Args = append([]string{"convert-book"}, args...)
	return run()
}

func TestRunKindRouting(t *testing.T) {
	root := t.TempDir()

	t.Run("article .md passes through to raw/articles/<slug>/article.md", func(t *testing.T) {
		src := filepath.Join(root, "clip.md")
		body := "---\ntitle: Why Estimates Are Wrong\n---\n# Estimates\nbody text\n"
		if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if code := runArgs("--source", src, "--slug", "estimates-are-wrong",
			"--kind", "article", "--repo-root", root); code != 0 {
			t.Fatalf("run exited %d, want 0", code)
		}
		got, err := os.ReadFile(filepath.Join(root, "raw", "articles", "estimates-are-wrong", "article.md"))
		if err != nil {
			t.Fatalf("expected article.md: %v", err)
		}
		// Passthrough must copy verbatim — no markitdown, no chapter split.
		if !strings.Contains(string(got), "# Estimates") || !strings.Contains(string(got), "title: Why Estimates Are Wrong") {
			t.Fatalf("clip not copied verbatim:\n%s", got)
		}
	})

	t.Run("video .txt -> raw/videos/<slug>/transcript.md", func(t *testing.T) {
		src := filepath.Join(root, "transcript.txt")
		if err := os.WriteFile(src, []byte("so today we talk about X\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code := runArgs("--source", src, "--slug", "hickey-simple-made-easy",
			"--kind", "video", "--repo-root", root); code != 0 {
			t.Fatalf("run exited %d, want 0", code)
		}
		if _, err := os.Stat(filepath.Join(root, "raw", "videos", "hickey-simple-made-easy", "transcript.md")); err != nil {
			t.Fatalf("expected transcript.md: %v", err)
		}
	})

	t.Run("unknown kind is rejected", func(t *testing.T) {
		src := filepath.Join(root, "x.md")
		_ = os.WriteFile(src, []byte("hi\n"), 0o644)
		if code := runArgs("--source", src, "--slug", "x", "--kind", "bogus", "--repo-root", root); code != 2 {
			t.Fatalf("bad --kind should exit 2, got %d", code)
		}
	})
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"effective-em":        "effective-em",
		"Clean Architecture":  "clean-architecture",
		"  Joy of Agility!  ": "joy-of-agility",
		"Foo__Bar  Baz":       "foo-bar-baz",
		"already-good":        "already-good",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTitleCase(t *testing.T) {
	cases := map[string]string{
		"A TALE OF TWO VALUES":                     "A Tale of Two Values",
		"WHAT IS DESIGN AND ARCHITECTURE?":         "What Is Design and Architecture?",
		"OBJECT-ORIENTED PROGRAMMING":              "Object-Oriented Programming",
		"SRP: THE SINGLE RESPONSIBILITY PRINCIPLE": "SRP — The Single Responsibility Principle",
		"THE WEB IS A DETAIL":                      "The Web Is a Detail",
		"SERVICES: GREAT AND SMALL":                "Services — Great and Small",
		"BOUNDARIES: DRAWING LINES":                "Boundaries — Drawing Lines",
		"DIP: THE DEPENDENCY INVERSION PRINCIPLE":  "DIP — The Dependency Inversion Principle",
	}
	for in, want := range cases {
		if got := titleCase(in); got != want {
			t.Errorf("titleCase(%q)\n  got  %q\n  want %q", in, got, want)
		}
	}
}

func TestRestoreChapterHeadings(t *testing.T) {
	in := "## 2 A TALE OF TWO VALUES\nbody\n## II STARTING WITH THE BRICKS\n## 3 PARADIGM OVERVIEW\n### ENCAPSULATION?\n"
	out, n := restoreChapterHeadings(in)
	if n != 2 {
		t.Fatalf("want 2 rewrites, got %d", n)
	}
	if !strings.Contains(out, "## Chapter 2: A Tale of Two Values") {
		t.Errorf("chapter 2 heading not restored:\n%s", out)
	}
	if !strings.Contains(out, "## Chapter 3: Paradigm Overview") {
		t.Errorf("chapter 3 heading not restored:\n%s", out)
	}
	// part headers (roman numeral) and sub-sections (H3) must be untouched
	if !strings.Contains(out, "## II STARTING WITH THE BRICKS") {
		t.Errorf("part header was wrongly rewritten:\n%s", out)
	}
	if !strings.Contains(out, "### ENCAPSULATION?") {
		t.Errorf("sub-section was wrongly rewritten:\n%s", out)
	}
}

func TestSplitOnChapterLines(t *testing.T) {
	md := "Title page\nTOC\n\nPreface\nprose\n\nChapter 1\n\nIntroduction\n\nbody one\n\nChapter 2\n\nThe Next One\n\nbody two\n"
	chs := splitOnChapterLines(splitLines(md))
	if len(chs) != 3 { // front-matter + 2 chapters
		t.Fatalf("want 3 chunks, got %d: %+v", len(chs), chs)
	}
	if chs[0].title != "front-matter" || !strings.Contains(chs[0].body, "Preface") {
		t.Fatalf("front-matter chunk wrong: %+v", chs[0])
	}
	if chs[1].title != "Chapter 1: Introduction" || !strings.Contains(chs[1].body, "body one") {
		t.Fatalf("chapter 1 chunk wrong: %+v", chs[1])
	}
	if !strings.Contains(chs[2].body, "body two") || strings.Contains(chs[1].body, "Chapter 2") {
		t.Fatalf("chapter boundary leaked: %+v", chs)
	}
	// fewer than two markers -> nil (caller keeps single file)
	if splitOnChapterLines(splitLines("just prose\nChapter 1\nonly one marker\n")) != nil {
		t.Fatalf("want nil for <2 markers")
	}
	// an inline 'see Chapter 5' reference must not be treated as a boundary
	if got := splitOnChapterLines(splitLines("see Chapter 5 for details\nmore\n")); got != nil {
		t.Fatalf("inline 'Chapter 5' should not match, got %+v", got)
	}
}

func TestSplitLinesDropsTrailingNewline(t *testing.T) {
	if got := splitLines("a\nb\n"); len(got) != 2 {
		t.Fatalf("want 2 lines, got %d (%q)", len(got), got)
	}
	if got := splitLines("a\r\nb\r\n"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("CRLF not normalised: %q", got)
	}
}
