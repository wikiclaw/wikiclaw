---
type: concept
sources: ["karpathy-llm-wiki"]
updated: 2026-06-15
---

# The LLM-wiki pattern

A method for building a personal knowledge base where an **LLM incrementally builds and maintains a persistent, interlinked wiki** that sits between you and your raw sources — instead of retrieving from raw documents at query time. The durable claim: **knowledge should be compiled once and kept current, not re-derived on every question** ([[raw/articles/karpathy-llm-wiki/article.md|Karpathy, LLM Wiki]]). This is the *reflexive* concept of this repository — the pattern this wiki itself instantiates (its `CLAUDE.md` is the "schema" the pattern calls for).

## Compounding wiki vs. RAG

Most LLM-plus-documents setups (NotebookLM, ChatGPT file uploads, most RAG systems) retrieve relevant chunks at query time and synthesise an answer — so the LLM **rediscovers knowledge from scratch on every question** and nothing accumulates. The pattern's alternative: when a source arrives the LLM *reads it, extracts the key information, and integrates it* — updating entity and concept pages, revising summaries, flagging where new data contradicts old claims, strengthening the evolving synthesis. The wiki is therefore a **persistent, compounding artifact**: cross-references already exist, contradictions are already flagged, and the synthesis already reflects everything read. It gets richer with every source added *and every question asked*.

## Three layers, three operations

- **Three layers.** (1) **Raw sources** — immutable source of truth the LLM reads but never edits. (2) **The wiki** — the LLM-owned layer of generated markdown (summaries, entity/concept pages, comparisons, an overview). (3) **The schema** — a config document (`CLAUDE.md` / `AGENTS.md`) stating the wiki's structure, conventions, and workflows. The schema is what makes the LLM "a disciplined wiki maintainer rather than a generic chatbot," co-evolved by human and LLM over time.
- **Three operations.** **Ingest** (read → discuss takeaways → write/refresh pages → update index → append log; a single source may touch 10–15 pages), **Query** (find pages via the index, synthesise with citations — and *file good answers back* as new pages so explorations compound), and **Lint** (periodic health check: contradictions, stale claims, orphan pages, missing concept pages and cross-references, data gaps).

## Navigation: index.md (content) and log.md (chronology)

Two special files navigate the wiki at scale without embedding-based RAG infrastructure. **`index.md`** is *content-oriented* — a catalog of every page with a one-line summary, organised by category; the LLM reads it first when answering a query. **`log.md`** is *chronological* — an append-only record of ingests/queries/lint passes; a consistent entry prefix (`## [YYYY-MM-DD] ingest | Title`) keeps it parseable with plain unix tools. Karpathy notes the index approach "works surprisingly well at moderate scale (~100 sources, ~hundreds of pages)."

## Division of labor and the Memex lineage

The human's job is **sourcing, exploration, and asking good questions**; the LLM's job is **everything else** — the summarizing, cross-referencing, filing, and bookkeeping. The argument for *why this works*: the tedious part of a knowledge base is not the reading or thinking but the **maintenance** (updating cross-references, keeping summaries current, noting contradictions), and humans abandon wikis because that burden grows faster than the value. LLMs don't get bored or forget a cross-reference and can touch 15 files in one pass, so maintenance cost falls toward zero. Karpathy frames the idea as a descendant of **Vannevar Bush's Memex (1945)** — a private, curated knowledge store with associative trails between documents; the piece Bush couldn't solve was *who does the maintenance*, and the LLM is that answer.

## Optional tooling

The pattern is deliberately modular (text-only sources need no image handling; a small wiki needs no search engine). Suggested add-ons: **Obsidian** as the browse-side "IDE" with graph view to spot hubs and orphans; the **Obsidian Web Clipper** to pull web articles into raw markdown; **Marp** for slide-deck answers and **Dataview** for frontmatter queries; and, as the wiki outgrows the index file, a local markdown search engine such as **qmd** (BM25 + vector + LLM re-rank, CLI and MCP). The wiki being "just a git repo of markdown files" yields version history and collaboration for free.
