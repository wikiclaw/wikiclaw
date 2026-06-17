---
name: lint-coverage
description: Audit whether a source's durable takeaways all have a concept-page home, or live only as source-page summary (un-minted, un-folded). Per-source, read-only check by default; minting/folding is human-gated. Tracked in coverage-backlog.md. Use for "lint coverage", "audit <source> coverage", "what does <source> still owe", "work down the coverage backlog".
---

# Lint source coverage (Complete-cover audit)

The **Complete-cover test** (`CLAUDE.md` → Ingest step 4): *every durable takeaway from every
meaningful chapter must land as a facet on some concept page.* The source page holds only
provenance, the book's own scaffold (its named lessons/steps/mantras), and outbound links — it is
**never** a parking lot for a stranded takeaway. A takeaway that has no concept facet home, and is
not merely the book's own labels, is **coverage debt**.

This is a **different axis** from drift (order-dependent concept pages, tracked by inline `[resync]`
markers + `/lint-concepts`). A page can be perfectly un-drifted while its source still has un-mined
chapters. Don't conflate them.

Pre-`Complete-cover-rule` sources owe an audit; the worklist lives in `coverage-backlog.md` at the
repo root. This skill **does not restate or override `CLAUDE.md`** — it is the interactive driver
for the coverage audit. Two modes: **check** (read-only, default) and **fix** (human-gated, per
source).

## Arguments

- (no arg) or `status`: print the `coverage-backlog.md` worklist (which sources are CLEAR vs
  UNAUDITED) and suggest the next-best source to audit.
- `<slug>` or `check <slug>`: run the read-only coverage audit for one source (e.g. `lint-coverage
  evolutionary-architectures`) and produce its punch-list. Does not write.
- `fix <slug>`: drive the human-gated mint/fold pass for one source (only after its check).

## Mode A — check one source (read-only)

Goal: a punch-list of that source's durable takeaways, each marked *covered* (has a facet home) or
*debt* (lives only on the source page).

1. **Read from `raw/`, not the wiki** (`CLAUDE.md` Hard rule). Enumerate the source's chapters
   under `raw/<type>/<slug>/` and read each meaningful one. The source page is a lossy summary — use
   it only to see what's *claimed* as covered, never as the authority for a fact.
2. **List each chapter's durable takeaways.** A durable takeaway is a portable, citable idea — not
   an anecdote, a Google-/author-specific implementation detail, or the book's own scaffold label.
3. **Check each takeaway for a concept-facet home.** For each one, search the concept layer for a
   page whose body already carries it as a cited facet:
   ```
   ls wiki/concepts | sed 's/.md//'                      # the concept set
   rg -l '<key phrase or idea>' wiki/concepts            # does any page already cover it?
   rg -l 'raw/<type>/<slug>/' wiki/concepts              # which pages already cite this source
   ```
   A takeaway summarised on the source page but cited by **no** concept page is the debt signal.
4. **Apply the audit test (keep it narrow).** A takeaway is debt only if it is a *durable, portable
   idea* living **only** as source-page summary, with no facet home, **and** not merely the book's
   own scaffold/labels. NOT debt (leave alone): the book's named model/scaffold on the source page
   with links out (e.g. Kerievsky's six mantras, Kiyosaki's ten steps), provenance, and anecdotes
   already folded as cited facets inside a concept.
5. **Report**, don't edit. Output a table: each debt takeaway, its source chapter, and a proposed
   disposition — **mint** a new idea-named concept, or **fold** as a cited facet into a named
   existing concept. Note where mint-vs-fold or granularity is genuinely uncertain. Never write in
   check mode.

## Mode B — fix one source (human-gated)

Only with explicit human go-ahead, and only after Mode A. Mirror the ingest loop (`CLAUDE.md` →
Ingest steps 4–7) and the coverage standing procedure.

1. **Confirm granularity with the human first.** Present the Mode A punch-list and the mint-vs-fold
   proposal; let the human set how many pages to mint vs fold (as done for google-sre). This is the
   gate — do not write before it.
2. **Re-read `raw/` for each takeaway you write** (never lift claims from another wiki page's
   paraphrase — that plays telephone and leaks one source's framing onto another).
3. **Mint or fold, per the agreement:**
   - **Mint** a new idea-named, book-agnostic concept page in the canonical skeleton (`CLAUDE.md` →
     Page conventions): `Lead (source-neutral) → Facets (one attributed claim each, citing its own
     raw chapter) → (optional) Tensions → Relationships`. Name it for the durable idea, not the
     book's slogan.
   - **Fold** a takeaway into an existing concept as a new cited facet (its own raw citation), and
     **add the source to that page's `sources:`** frontmatter. A Cross-source note is for the
     *relationship*, not the takeaway itself.
4. **Wire it up:** make every new cross-link reciprocal (add the return relationship note on the
   linked page); update the source page (link the new concepts; clear any "not yet mined" note);
   update `index.md`; append the full narrative to `log.md`.
5. **Mark the source CLEAR** in `coverage-backlog.md`: flip `[ ]`→`[x]`, add the date, a one-line
   gist, and `See log <YYYY-MM-DD>`. Keep it terse — the narrative lives in `log.md`, not here.
6. **Verify before reporting done:**
   ```
   rg -o --no-filename '\[\[[a-z0-9-]+\]\]' wiki index.md coverage-backlog.md | sed -E 's/\[\[|\]\]//g' | sort -u
   # compare against existing pages (ls wiki/concepts|comparisons|sources + overview) → broken / orphan
   rg -n '\[verify\]|\[resync\]' wiki index.md log.md coverage-backlog.md
   ```
   Quote-grounding audit: every quoted string must be verbatim in the `raw/` file cited beside it
   (prefer paraphrase per the Hard rules). Confirm no term coined by one source is attributed to
   another.

## Relationship to /lint-concepts

Run **coverage** (this skill) and **drift** (`/lint-concepts`) as separate passes — different axes.
A source freshly cleared here may have *enriched* an existing multi-source page with a new facet; if
that tips the page into the first-writer-wins shape, `/lint-concepts` Mode A will catch it next run.
Conversely, re-synthesizing a drifted page never changes coverage. Coverage debt is tracked in
`coverage-backlog.md` (by source, because a missing facet has no page to mark); drift debt is
tracked by inline `[resync]` markers (by page, co-located so it can't go stale).

## Hard rules (from CLAUDE.md)

- **Ground in `raw/`, not the wiki.** Re-read the cited raw for every claim you write.
- **Don't fabricate.** No source = say so / leave a `[verify]` marker; never invent support.
- **Don't silently overwrite human-authored notes** — check mode never edits; fixes are per-source
  and confirmed.
- **Integrate, don't append.** A folded takeaway joins the facet body and the source joins
  `sources:`; it is never parked as a footnote that leaves one source owning the page.
- `raw/` is read-only truth — read from it, never hand-edit.
- Keep ingest idempotent: every facet cites its own raw chapter; concept pages pass the convergence
  test.
