---
name: lint-concepts
description: Find and fix order-dependent ("first-writer-wins") concept pages in wiki/concepts/ — pages whose body is owned by whichever source arrived first instead of being a source-neutral, facet-structured synthesis. Read-only check by default; per-page re-synthesis is human-gated. Use for "lint the concepts", "check for drifted concept pages", "re-synthesize <page>".
---

# Lint concept pages for order-dependence (drift)

Concept pages must be **order-independent**: a source-neutral lead, a facet-structured body
where each claim cites its own raw chapter, and `sources:` listing *every* contributing source
(see `CLAUDE.md` → Page conventions, and the Lint → "Drift check"). A page *drifts* when one
source owns the whole body and later sources are bolted on as footnotes — re-ingesting the same
sources in a different order would then yield a different page.

This skill **does not restate or override `CLAUDE.md`** — it is the interactive driver for its
Lint → Drift-check workflow. Two modes: **check** (read-only, default) and **re-synthesize**
(human-gated, per page).

## Arguments

- (no arg) or `check`: run the read-only drift check over `wiki/concepts/` and report the
  worklist. Safe to schedule (`/loop`, `/schedule`) for detection only.
- `<page>` or `resync <page>`: re-synthesize one named concept page (e.g. `lint-concepts
  executable-specifications`).

## Mode A — check (read-only)

1. **Mechanical signal.** Flag every concept page that has a `## Cross-book` / `## Cross-source`
   section but lists only **one** source in `sources:` frontmatter (the first-writer-wins shape):
   ```
   for f in wiki/concepts/*.md; do
     rg -qi '^##.*(cross-book|cross-source)' "$f" || continue   # catches "## Related & cross-book" too
     [ "$(rg -m1 '^sources:' "$f" | grep -o '"' | wc -l)" -le 2 ] && echo "drift? $f"
   done
   ```
   Also flag pages whose body cites raw slugs (`raw/<type>/<slug>/`) for sources absent from
   `sources:` — a sign claims aren't tied to the frontmatter.
2. **Confirm by judgment — the convergence test.** For each mechanical hit, decide: *would
   deleting the page and re-ingesting its sources in any order yield a materially equivalent
   page?* A page legitimately originated by a single source (no other source contributes) is
   **not** drifted; don't flag it.
3. **Report**, don't edit. List confirmed drifted pages with a one-line reason each, and offer to
   either drop a `[resync]` marker on them (tracks the debt) or re-synthesize a chosen one now.
   Never rewrite a page in check mode.
4. Outstanding markers across the wiki:
   ```
   rg -n '\[verify\]|\[resync\]' wiki index.md log.md
   ```

## Mode B — re-synthesize one page (human-gated)

Only with explicit human go-ahead for that page. Never run unattended or in bulk.

1. **Gather sources, then read `raw/` — not the wiki.** Read the target page to collect every
   source it cites or references (frontmatter `sources:`, raw-chapter wikilinks, source-page
   wikilinks, Cross-book/Cross-source mentions). Then **re-read the actual `raw/` chapters** for
   those sources and re-derive each claim from them. Do **not** rewrite from the page's own
   paraphrase or from a sibling concept/source page — that plays telephone and leaks one source's
   framing or coined terms onto another (the exact failure this skill exists to remove). Pull in
   no new sources and invent no claims.
2. **Propose the new shape before writing.** Summarize the intended source-neutral lead and the
   facet list (with which source(s) support each facet) and confirm with the human.
3. **Rewrite into the canonical skeleton** (`CLAUDE.md` → Page conventions):
   `Lead (source-neutral) → Facets/Mechanisms (one attributed claim each, citing its own raw
   chapter) → (optional) Tensions/Open questions → Relationships (Cross-book/Cross-source =
   relationship statements only)`. Preserve every existing claim — re-home it as a facet, don't
   drop it.
4. **Fix metadata & links.** Set `sources:` to every contributing source; bump `updated:`. Make
   all cross-links reciprocal (add the return relationship note on the linked page).
5. **Verify, then clear the marker.**
   - **Quote-grounding audit (anti-hallucination):** every "quoted" string on the page must
     appear verbatim in the `raw/` file cited beside it. Normalise (lowercase, collapse
     whitespace, drop punctuation), split each quote on `…`, strip `[]` insertions, and confirm
     each fragment is a substring of the cited raw. Fix any near-quote to be exact or demote it to
     paraphrase. Also confirm no term coined by one source is attributed to another.
   - Wikilink + marker lint:
     ```
     rg -o --no-filename '\[\[[a-z0-9-]+\]\]' wiki index.md log.md | sed -E 's/\[\[|\]\]//g' | sort -u
     rg -n '\[verify\]|\[resync\]' wiki index.md log.md
     ```
   - Re-run Mode A's mechanical signal on the page to confirm it no longer flags, then clear the
     `[resync]` marker.
6. Append a `## [YYYY-MM-DD] lint | re-synthesized <page>` line to `log.md`.

## Forward-looking (not built yet)

The same check should eventually propose **merging** near-duplicate concept pages and
**splitting** overloaded ones (signals: `log.md` history, shared `sources:`, wikilink overlap,
page size), surfaced as `[merge?]` / `[split?]` markers for a human decision. Out of scope for
now — flag candidates in prose if you notice them, don't act.

## Hard rules (from CLAUDE.md)

- **Don't silently overwrite human-authored notes** — check mode never edits; re-synthesis is
  per-page and confirmed.
- Never fabricate. Re-synthesis re-homes existing claims and **re-reads the cited `raw/`** (never
  rewrites from another wiki page's paraphrase); if a claim has no source, leave a `[verify]`
  marker rather than inventing support. Quotes must be verbatim from the cited raw.
- `raw/` is read-only truth — read from it, never hand-edit.
- Keep ingest idempotent: every facet cites its own raw chapter; `sources:` lists all
  contributing sources; the page passes the convergence test.
