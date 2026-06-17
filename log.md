# Log

Append-only. Format: `## [YYYY-MM-DD] ingest|query|lint | <title>`

## [2026-06-15] ingest | LLM Wiki (Andrej Karpathy) — demo source

Seed/demo ingest shipped with the template so a fresh clone shows a real (tiny) populated wiki to imitate, not a blank page. Converted the clipped gist into `raw/articles/karpathy-llm-wiki/article.md`, wrote the source page [[karpathy-llm-wiki]] and the single concept page [[llm-wiki-pattern]] (the reflexive "pattern this wiki itself instantiates"), and seeded `index.md` and `overview.md`. To start your own wiki, ingest a source with `/ingest-book` or `/ingest-clip`, then delete this demo source and its lines in `index.md` / `overview.md`.
