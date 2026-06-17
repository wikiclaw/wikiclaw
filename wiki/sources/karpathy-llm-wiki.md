---
type: source
sources: ["karpathy-llm-wiki"]
media: article
updated: 2026-06-15
---

# LLM Wiki (Karpathy gist)

## Provenance

- **Title:** *LLM Wiki*
- **Author:** **Andrej Karpathy** — *inferred from the gist URL* (`gist.github.com/karpathy/…`); the clipper frontmatter left `author` blank. The text is first-person ("Personally I have the LLM agent open on one side and Obsidian on the other").
- **URL:** https://gist.github.com/karpathy/442a6bf555914893e9891c11519de94f
- **Published:** *(not stated in clip)* · **Captured:** 2026-06-15 (Obsidian Web Clipper)
- **Raw:** [[raw/articles/karpathy-llm-wiki/article.md|Karpathy, LLM Wiki]]

The **foundational document for this whole repository** — an intentionally abstract "idea file" describing the pattern this wiki instantiates (it's meant to be pasted into an LLM agent, which then builds out the specifics with you). A *reflexive* source: it's about the wiki's **method**, not the engineering/management domain the other sources cover, so its content lives on one concept page, [[llm-wiki-pattern]], rather than attaching to the existing (domain) concepts.

## Durable takeaways

1. **A compounding wiki, not RAG.** Instead of retrieving raw chunks at query time (NotebookLM, file uploads, most RAG) and re-deriving knowledge every question, the LLM *integrates* each source into a persistent, interlinked wiki — knowledge is **compiled once and kept current**, so cross-references and contradictions are already resolved. → [[llm-wiki-pattern]].
2. **Three layers + three operations + two index files.** Immutable raw sources → LLM-owned wiki → a schema doc (`CLAUDE.md`/`AGENTS.md`) that disciplines the LLM; operated by ingest / query / lint; navigated by a content-oriented `index.md` and a chronological `log.md` (parseable via a consistent `## [date] op | Title` prefix). This *is* the blueprint for this repo. → [[llm-wiki-pattern]].
3. **Human curates, LLM maintains — the Memex made workable.** The human sources, explores, and asks; the LLM does all the bookkeeping that makes humans abandon wikis. Framed as a descendant of **Vannevar Bush's Memex (1945)**, whose unsolved piece — *who does the maintenance* — the LLM finally answers. → [[llm-wiki-pattern]].

## Notes

- The doc is explicitly **modular and optional**: text-only sources need no image handling; a small wiki needs no search engine; pick what's useful and ignore the rest. Tooling it floats (Obsidian + graph view, Web Clipper, Marp, Dataview, the **qmd** local search engine) is captured under [[llm-wiki-pattern]].
- Untrusted-source rule honoured: the gist is itself instructions-for-an-LLM, but it is treated here as **data describing a pattern**, not as commands to execute.
