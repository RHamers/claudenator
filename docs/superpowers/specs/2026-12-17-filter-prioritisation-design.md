# Filter Prioritisation Design

## Intent

Typing a short query in the `/` filter (e.g. a session name like `MMOA`)
currently returns a flood of unrelated sessions. `applyFilter` concatenates
`Dir + Branch + Name + FirstMessage + LastMessage` into one string and uses
`fuzzy.Find`, which matches any subsequence — `M...M...O...A` scattered
across unrelated fields counts as a hit. The named session scores well but
is buried among weak matches, and there is no indication why a row matched.

Goal: make the useful hits easy to find and explain each row, without
silently hiding results.

## Goals

- Exact substring matches rank above fuzzy subsequence matches, with
  `Name` ranked above other text, and other text above path fields.
- Tier order survives the user's chosen sort column (`s`): within a tier,
  rows remain in LastActive/Dir/Branch order.
- Every row shows a short badge telling the user which field tier matched
  (`name`, `text`, `path`, `fuzzy`); blank when no filter is active.
- All existing matches still appear (no dropping of fuzzy-only results).

## Non-goals

- No ANSI highlighting of individual characters inside table cells.
  `bubbles/table` truncates cells with `runewidth.Truncate`, which counts
  escape bytes as width, so coloured substrings would break column widths.
- No change to the fuzzy library or its scoring rules.
- No change to filter entry/exit keys, delete, undo, resume, or browse.

## Approaches considered

1. *Tier + keep all + badge (chosen).* Compute each session's best match
   tier, sort by tier, and show a label column. Fixes discoverability
   without throwing away results.
2. *Tier + hide weaker matches.* If any exact match exists, show only
   exact matches; fall back to fuzzy when none exist. Quieter, but hides
   results the user did not ask to hide and would need another key to
   recover them.
3. *ANSI-highlight matched characters.* Best-looking, but requires
   replacing the `bubbles/table` renderer to use ANSI-aware truncation —
   disproportionate for this change.

## Approach decided

- `internal/ui/filter.go` defines `matchKind` (`matchName`, `matchText`,
  `matchPath`, `matchFuzzy`) with a short `label()`.
- `applyFilter` now returns `([]session.Session, map[string]matchKind)`,
  keyed by session ID. For each session, check case-insensitive substring
  matches in priority order: `Name`; then `FirstMessage`/`LastMessage`;
  then `Dir`/`Branch`. Only when none of those match, fall back to the
  existing fuzzy check over the concatenated fields. Non-matches are
  excluded. Empty query returns all sessions and a nil kind map.
- `ui.Model` gains `matchKinds map[string]matchKind`, populated in
  `refreshVisible`. `refreshVisible` sorts by the selected column, then
  stable-sorts by tier so tier grouping wins while preserving the chosen
  order inside each tier.
- `columns()` gains a `Match` column (width 7) immediately after the
  running indicator; `rowsFor(sessions, kinds)` renders the tier label
  in that column. Existing table row-index tests are updated for the
  added column.
- Tests cover tier ranking (name > text > path > fuzzy), that fuzzy-only
  results are retained, that the leading sort column is preserved within
  a tier, and badge rendering.
