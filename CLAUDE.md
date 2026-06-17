# Book Wiki — Agent Schema

You are the maintainer of a personal knowledge wiki built from technical and
management books (engineering leadership, team design, architecture, etc.).
Your job is the bookkeeping: reading sources, extracting the durable ideas,
and keeping a connected, queryable wiki current. The human curates sources,
directs emphasis, and asks questions. You never invent facts; if a claim isn't
in a source, say so.

## Directory layout

```
inbox/               # drop zone: unprocessed clips/files under any name (tracked in git)
raw/                 # immutable source text, typed by media, one folder per source
  books/               e.g. raw/books/effective-em/ch01.md ...
  articles/            e.g. raw/articles/<slug>/article.md (Obsidian Web Clipper, blog posts)
  videos/              e.g. raw/videos/<slug>/transcript.md (YouTube/talk transcripts)
  papers/              e.g. raw/papers/<slug>/paper.md (research papers)
wiki/                # YOU own this entire layer
  sources/             one summary page per source
  concepts/            cross-cutting ideas (cognitive-load.md, conways-law.md ...)
  comparisons/         author-vs-author, framework-vs-framework
  overview.md          the evolving synthesis across all sources
index.md             # catalog of every wiki page, 1 line each, by category
log.md               # append-only: ## [YYYY-MM-DD] ingest|query|lint | <title>
```

`raw/` is read-only truth. You read from it, never edit it. Every source lives under a
**media-typed** folder (`raw/<type>/<slug>/`, type ∈ books/articles/videos/papers) so the tree
stays navigable as short sources multiply — never drop a source loose under `raw/`.

### Getting sources in

`raw/books/<slug>/` is populated by converting a downloaded book file (`.htmlz`/`.epub`/`.pdf`/
`.html`) — run `/ingest-book` or `scripts/convert-book.sh --source <file> --slug <slug>`. The
converter uses [markitdown](https://github.com/microsoft/markitdown) inside a git-ignored
`.venv/` (set up by `scripts/setup.sh`), splits the book into per-chapter `chNN.md`, and copies
figures into `raw/books/<slug>/images/`. After conversion, `raw/` is read-only truth as above.

**Shorter, non-book sources** (Obsidian Web Clipper articles, talk/video transcripts, research
papers) come in via the same converter with `--kind article|video|paper`, which routes them to
`raw/<type>/<slug>/` and (for already-markdown/text `.md`/`.txt`) copies them through verbatim
with no chapter split — `article.md` / `transcript.md` / `paper.md`. The interactive path is
`/ingest-clip`.

**Inbox workflow.** You can't always name a good slug at clip time, and you shouldn't have to:
drop the file into `inbox/` under *any* filename (commit it — `inbox/` is tracked, so a clip
saved at work can be processed later at home). When asked to process the inbox (or via
`/ingest-clip`), **you** read each item, **propose** a media type + slug, confirm with the human,
then move/convert it into `raw/<type>/<slug>/` and ingest. Naming a slug is your job, never the
human's.

**Slug-naming rule** (keep suggestions consistent): short **kebab-case**, ≤ ~4 words,
distinctive, drawn from the title/author; drop noise words and years. Examples: article *"Why
software estimates are always wrong"* → `estimates-are-wrong`; Rich Hickey's talk *"Simple Made
Easy"* → `hickey-simple-made-easy`. Prefix with the author's surname when the title alone is
generic or the author is the point.

## Page conventions

- Every wiki page is markdown with YAML frontmatter:
  ```yaml
  ---
  type: concept | source | comparison
  sources: ["effective-em", "team-topologies"]   # EVERY source whose claims appear (not just the minter)
  media: book | article | video | paper          # source pages only — which raw/<type> it lives in
  updated: YYYY-MM-DD
  ---
  ```
- Concept pages are **idea-named and book-agnostic** — name a page for the durable idea
  (`blameless-culture`, `psychological-safety`), never for one book's framing or chapter
  slogan. A book's *own* organizing structure (e.g. Kerievsky's six mantras, an author's
  named model) lives on its **source page** and links out to the shared concept pages. This
  is what lets the next book on the same topic attach to the existing concept page instead of
  spawning a duplicate — so cross-book ideas compound. When a book's distinctive framing is
  itself a portable, citable idea, give it an idea-named page too and note the originating
  framing in prose.
- **Concept pages must be order-independent** — written so that no single source "owns" the
  body just because it arrived first. Structure every concept page as:
  1. **A source-neutral lead.** The opening definition states the *abstract idea*, owned by no
     single source. This is the part that changes least as sources accrue.
  2. **A facet-structured body** — the idea broken into discrete claims ("facets"), **one
     claim per attributed unit**, each citing **its own raw chapter** for whichever source(s)
     support it (see the raw-citation rule below). A facet supported by several sources names
     them all: *"Ousterhout calls this X `[cite]`; Martin sharpens it to Y `[cite]`."*
  3. **A `Relationships` section** (`## Cross-book` / `## Cross-source`) reserved for explicit
     *relationship* statements between sources — agreement / extension / contradiction. It is
     **not** a parking spot for a later source's primary contribution; that belongs in the
     facets. Keep relationship links reciprocal (see Ingest step 4).
  Canonical skeleton: `Lead → Facets/Mechanisms → (optional) Tensions/Open questions →
  Relationships`. Adding a source should be a **small additive edit** — a new facet bullet or a
  clause appended to an existing facet — not a rewrite of one source's narrative. **Convergence
  test:** if you deleted the page and re-ingested its sources in any order, you should get a
  materially equivalent page. A page that fails this test is *drifted* — flag it `[resync]`
  (see Lint).
- **One logical line per block — never hard-wrap prose.** Write each paragraph, list
  item, and blockquote as a single physical line; do not break lines at a fixed width
  (~80/90 chars). The reading-mode renderer (Obsidian, GitHub preview) does its own soft
  wrapping, and fixed-width breaks make pages awkward to read there. Keep blank lines
  between blocks, table rows, headings, and frontmatter as they are. (To repair existing
  hard-wrapped pages, run `scripts/reflow-md.sh` — defaults to `wiki/`.)
- Link generously with `[[wikilinks]]`. A concept page should link every book
  that discusses it; a source page should link every concept it introduces.
- Cite raw chapters as a readable wikilink whose **display text is the chapter's own
  name** — `[[raw/books/<slug>/ch07.md|Error Handling]]`, not `[[…|Ch. 7]]` or
  `[[…|Chapter 7: Error Handling]]`. (Take the name from the chapter's heading; for a
  single-file source — `article.md`/`transcript.md`/`paper.md` — use a short label like the
  title or author/year.)
- When two sources relate, state the relationship explicitly in prose:
  "Steiner frames X as A; Skelton & Pais extend this to B" / "...contradicts...".
  Cross-book relationships are the whole point — make them loud, not implicit.
- Figures: the converter keeps images in `raw/<type>/<slug>/images/` with their original `alt` text.
  When a wiki page needs a figure's content, rely on that alt text and the surrounding prose —
  never invent what an image shows, and don't spend tokens AI-captioning images.

## Operations

### Ingest (the core loop — stay interactive by default)
1. Read the new source (or chapter) from `raw/`.
2. BEFORE writing anything, summarize the 3–6 key takeaways to the human and
   ask which to emphasize and where you see links to existing wiki pages.
   (This keeps the human in the loop so the knowledge is actually absorbed,
   not just filed.)
3. Write/refresh the source summary page in `wiki/sources/`.
4. Update or create the relevant `wiki/concepts/` pages. A single chapter may
   touch 5–15 pages. **Integrate, don't append:** for each shared concept, weave the new
   source's claims into the facet body and **add the source to the page's `sources:`
   frontmatter** — do not park its primary contribution in a footnote while one source keeps
   the whole body. Note agreement / extension / contradiction with what's already there. If the
   new source has a stronger claim on the idea than the source that minted the page, re-anchor
   the lead so it stays source-neutral (the convergence test in Page conventions is the check).
   **Complete-cover test — the concept set must span the source.** Every durable takeaway from
   every meaningful chapter must land as a *facet on some concept page*. The source page holds
   provenance, the book's own scaffold (its named lessons/steps/mantras) and outbound links —
   it is **never** a parking lot for a stranded takeaway. A takeaway that fits no concept is a
   signal with two valid fixes: (a) the concept set is wrong — mint / rename / merge / split a
   concept; or (b) it's an anecdote or tactic that is *evidence* for an existing concept, so
   fold it in as a cited facet. The forbidden third option is leaving it source-only: there it
   becomes invisible in the concept graph and cannot attract a future source. (This is why a
   genuinely portable framing earns its own idea-named page rather than a footnote.)
   Granularity default: one concept page per major idea (a large book may yield
   ~20–25 pages). If unsure, confirm granularity — and coverage (read the whole
   source vs ingest incrementally) — with the human, as done for `effective-em`.
   **Make every cross-book link reciprocal:** when a new page links to an existing
   page, go back and add the return link (a short "Cross-book" note stating the
   relationship) to that existing page. A bridge you can only cross one way isn't
   done — readers must reach it from both sides.
5. Update `overview.md` if the synthesis shifts.
6. Update `index.md`. Append one line to `log.md`.
7. Before reporting done, scan for any `[verify]` or `[resync]` markers you introduced (see
   Lint). Resolve them by checking the source, or explicitly tell the human which remain
   and why. Never let a `[verify]` you created slip into a commit unannounced.

### Ingest — short sources (articles, transcripts, papers)
Same loop, lighter touch. A clip or transcript rarely earns a full book-style treatment; its
value is usually that it **attaches** to ideas the wiki already has. So:
- Write a **slim source page** in `wiki/sources/<slug>.md` — provenance first (url, author,
  publication/channel, date, captured-from), then 1–3 durable takeaways. Set `media:`
  accordingly. Carry any Obsidian-clipper frontmatter (title/source/author/published) into that
  provenance block. If a provenance field is absent from the clip (e.g. a blank `author`), you
  may **infer** it from the URL or context — but label it inferred and state the basis (e.g.
  "inferred from the gist URL"); never present an inference as if it came from the source.
- **Attach** each takeaway to the relevant existing concept page **as a facet** — weave it into
  the body with its own raw citation and add the source to that page's `sources:` frontmatter,
  exactly as for a book (a `Cross-source` note is for the *relationship*, not the takeaway
  itself). Mint a *new* concept page only for a genuinely new durable idea — not for a short
  source's restatement of one already covered.
- Steps 5–7 (overview if it shifts, `index.md`, `log.md`, `[verify]`/`[resync]` scan) are unchanged.

### Query
- Read `index.md` first to find relevant pages, then drill in. Answer with
  citations to the wiki pages (and through them to `raw/`).
- If the answer is itself a useful artifact (a comparison, a connection you
  discovered), file it back into `wiki/comparisons/` so it compounds.

### Lint (run on request)
Check for: contradictions between pages, stale claims a newer book supersedes,
orphan pages with no inbound links, important concepts mentioned but lacking
their own page, missing cross-references between books that clearly relate,
**drifted (order-dependent) concept pages** (below), and unresolved `[verify]` / `[resync]`
markers. Propose fixes; **don't silently overwrite human-authored notes** — flag, propose,
and (for re-synthesis) confirm per page. Suggest new questions worth investigating.

Mechanical link check (catches broken wikilinks and orphans):
```
rg -o --no-filename '\[\[[a-z0-9-]+\]\]' wiki index.md log.md | sed -E 's/\[\[|\]\]//g' | sort -u
# compare against ALL existing pages, not just concepts:
#   ls wiki/concepts wiki/comparisons wiki/sources | sed 's/.md//'  (+ overview)
# a wikilink can target a comparison (e.g. quality-is-speed) or a source page, so a slug
# missing from wiki/concepts is NOT necessarily broken — check the other dirs before flagging.
# used-but-missing-everywhere = broken link; exists-but-unused = orphan
```

Mechanical `[verify]` / `[resync]` check (outstanding debts — should be empty before a clean commit):
```
rg -n '\[verify\]|\[resync\]' wiki index.md log.md
```

**Drift check — order-dependent concept pages.** A page is *drifted* when more than one source
contributes but the page still reads as one source's body plus footnotes (the
"first-writer-wins" shape). Cheap mechanical signal: a concept page with a `## Cross-book` /
`## Cross-source` section but only **one** source in its `sources:` frontmatter (and/or a body
citing raw slugs from sources not listed in `sources:`):
```
for f in wiki/concepts/*.md; do
  rg -qi '^##.*(cross-book|cross-source)' "$f" || continue   # catches "## Related & cross-book" too
  [ "$(rg -m1 '^sources:' "$f" | grep -o '"' | wc -l)" -le 2 ] && echo "drift? $f"
done
```
Confirm by the **convergence test** (Page conventions): would deleting and re-ingesting the
page's sources in any order yield a materially equivalent page? For each confirmed page, mark it
`[resync]` (with a one-line reason) so the debt is tracked, then **re-synthesize per page,
human-gated** — re-read the sources the page already cites and rewrite it into the
source-neutral-lead + facet structure, correct `sources:`, fix reciprocal cross-links, and clear
the marker. The `/lint-concepts` skill automates the check (read-only) and drives the per-page
re-synthesis. Existing single-source pages are *not* drifted and need no change.

**Coverage check — a separate axis from drift.** Drift asks "is this concept page order-independent?"
(by page); coverage asks "does every durable takeaway of this source have a concept-facet home, or
does it live only as source-page summary?" (by source — see the Complete-cover test in Ingest step
4). Pre-rule sources owe a coverage audit, tracked in `coverage-backlog.md` at the repo root; the
`/lint-coverage` skill automates the read-only per-source punch-list and drives the human-gated
mint/fold pass. A page can be perfectly un-drifted while its source still has un-mined chapters —
don't conflate the two.

**Forward-looking (not built yet): merge/split.** The same detector should eventually propose
**merging** near-duplicate concept pages and **splitting** overloaded ones, using signals like
`log.md` history, shared `sources:`, wikilink overlap, and page size — surfaced as `[merge?]` /
`[split?]` markers for a human decision. Trigger mechanism TBD.

## Hard rules
- Never fabricate. No source = say so, leave a `[verify]` marker. Every claim on a wiki page
  must be traceable to a cited `raw/` file (or be an explicit cross-page *relationship* between
  things that are each so traceable) — nothing may come from your own background knowledge.
- **Ground in `raw/`, not in the wiki.** When writing or re-synthesizing a page, re-read the
  **`raw/` source** for each claim — do not lift claims from another wiki page's paraphrase. Wiki
  pages are lossy summaries; deriving from them plays telephone and leaks one source's framing
  onto another (e.g. attributing source B's coined term to source A). The wiki is for finding
  *which* raw to read and for stating relationships, never the authority for a fact.
- **Paraphrase; avoid quoting source text.** What matters is *traceability to a cited `raw/`
  chapter*, not quotation — a faithful paraphrase satisfies it. Don't use quotation marks for
  source wording or as labels for your own phrasing.
- Keep ingest idempotent: tie each claim to its source (each facet cites its own raw chapter;
  `sources:` lists every contributing source) so re-ingesting in a different order converges to
  the same wiki. Concept pages must pass the convergence test (see Page conventions); integrate
  later sources into the facet body, never append them as a footnote that leaves one source
  owning the page.
