# wikiclaw — an LLM-maintained knowledge wiki

A template for a personal knowledge wiki where an **LLM does the bookkeeping**. You curate the
sources and ask the questions; the agent reads each book / article / talk / paper, extracts the
durable ideas, and keeps a connected, queryable wiki of **source-neutral concept pages** current.

It's just a git repo of markdown — so version history, browsing (Obsidian, GitHub preview), and
collaboration come for free.

## Why this, not RAG?

Most "LLM + your documents" setups (NotebookLM, file uploads, most RAG) retrieve raw chunks at
query time and **re-derive knowledge from scratch on every question** — nothing accumulates. Here
the agent *integrates* each source as it arrives: it updates concept pages, weaves in new claims,
flags contradictions, and strengthens the synthesis. The wiki is a **persistent, compounding
artifact** that gets richer with every source added and every question asked. (The pattern is
described in the shipped demo source, [Andrej Karpathy's "LLM Wiki"](wiki/sources/karpathy-llm-wiki.md);
the concept page is [`wiki/concepts/llm-wiki-pattern.md`](wiki/concepts/llm-wiki-pattern.md).)

## How it works

Three layers and three operations:

- **`raw/`** — immutable source of truth. The agent reads it, never edits it. One folder per
  source, typed by media: `raw/books/`, `raw/articles/`, `raw/videos/`, `raw/papers/`.
- **`wiki/`** — the agent-owned layer: `concepts/` (cross-cutting ideas), `sources/` (one summary
  per source), `comparisons/`, and `overview.md` (the evolving synthesis).
- **`CLAUDE.md`** — the schema: the conventions and workflows that turn a generic chatbot into a
  disciplined wiki maintainer. **Read it; it is the heart of the template.**

Operations: **ingest** (read → discuss takeaways → write/refresh pages → update index → log),
**query** (answer from the wiki with citations back to `raw/`), and **lint** (health check:
contradictions, stale claims, orphans, missing cross-links, drift).

## Quickstart

Prerequisites: **Go ≥ 1.26** (the conversion/reflow tools) and **Python ≥ 3.10** (for
[markitdown](https://github.com/microsoft/markitdown), the HTML/epub/pdf → markdown engine).

```sh
# 1. One-time: build the git-ignored .venv with markitdown
scripts/setup.sh

# 2. Convert a source into raw/ (routes by --kind)
scripts/convert-book.sh --source path/to/book.epub --slug your-slug --kind book
scripts/convert-book.sh --source inbox/clip.md       --slug some-article --kind article

# 3. Ingest it — open your agent in this repo and run the skill
#    /ingest-book   (full books)        /ingest-clip  (articles, transcripts, papers)
#    /lint-concepts (drift check)       /lint-coverage (coverage audit)
```

Then ask the agent questions; good answers get filed back into `wiki/comparisons/` so explorations
compound too. Browsing with [Obsidian](https://obsidian.md) (graph view to spot hubs and orphans)
is recommended but optional.

The repo ships with **one demo source** (the Karpathy gist) so a fresh clone shows a real, tiny
populated wiki. Once you've ingested your own first source, delete `raw/articles/karpathy-llm-wiki/`,
`wiki/sources/karpathy-llm-wiki.md`, `wiki/concepts/llm-wiki-pattern.md`, and their lines in
`index.md` / `wiki/overview.md`.

## The skills

The four agent skills under `.claude/skills/` (`ingest-book`, `ingest-clip`, `lint-concepts`,
`lint-coverage`) are also published standalone at
**[wikiclaw/skills](https://github.com/wikiclaw/skills)** so you can drop them into any project.
This template vendors a copy for clone-and-go.

## Licensing

The **engine** (this schema, the skills, and the scripts) is released under the [MIT License](LICENSE).

**Ingested content is governed separately.** `raw/` holds third-party material and the wiki holds
paraphrases of it. The schema's "paraphrase, never quote" rule keeps pages as your own synthesis,
but **you** are responsible for the licensing of whatever you ingest. If you publish a wiki built
from copyrighted sources, restrict it to public-domain / openly-licensed / fair-use material and
consider keeping copyrighted `raw/` text out of the public repo (publish only the wiki synthesis
plus provenance pointers).
