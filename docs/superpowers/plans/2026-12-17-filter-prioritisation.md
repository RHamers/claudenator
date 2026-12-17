# Filter Prioritisation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rank `/`-filter results by match quality (name → text → path → fuzzy) and show a badge explaining why each row matched.

**Architecture:** `applyFilter` assigns each session one `matchKind` tier using case-insensitive substring checks before falling back to the existing fuzzy subsequence search. The UI stores those tiers keyed by session ID, sorts by the user's chosen column first and then stable-sorts by tier, and renders the tier label in a new `Match` table column.

**Tech Stack:** Go, bubbletea/bubbles table, `github.com/sahilm/fuzzy` (already a dependency).

**Spec:** `docs/superpowers/specs/2026-12-17-filter-prioritisation-design.md`

## Global Constraints

- No new third-party dependencies.
- No ANSI escape sequences inside table cell values.
- Tier ordering must override the selected sort column, while the selected column still orders rows inside a tier.
- All fuzzy-only matches are retained; nothing is hidden.

## Review Focus

- A query that is a substring of `Name` and also of a message must be labelled `name`, not `text`.
- A query with matching letters scattered across fields (e.g. `MMOA` in a path) must still appear, labelled `fuzzy`, not be dropped.
- Case-insensitive matching: `mmoa` must match a name stored as `MMOA`.
- Pressing `s` after filtering must not push a weak match above a name match.
- No active filter must leave the `Match` column blank rather than showing a stale label.

---

### Task 1: Tiered filter matching

**Files:**
- Modify: `internal/ui/filter.go`
- Modify: `internal/ui/filter_test.go`

**Interfaces:**
- Consumes: `session.Session` (`ID`, `Dir`, `Branch`, `Name`, `FirstMessage`, `LastMessage`), `fuzzy.Find(query, sources)`.
- Produces:
  - `type matchKind int`; constants `matchName`, `matchText`, `matchPath`, `matchFuzzy` defined as `iota + 1` (so the zero value is "no match"); method `(k matchKind) label() string` returning `""` for the zero value and `"name"`, `"text"`, `"path"`, `"fuzzy"` for the four tiers.
  - `func applyFilter(all []session.Session, query string) ([]session.Session, map[string]matchKind)` — second result keyed by `session.ID`, nil for empty query.

- [ ] **Step 1: Update existing tests for the new `applyFilter` signature**

In `internal/ui/filter_test.go`, change each `result := applyFilter(...)` to `result, kinds := applyFilter(...)`, and in `TestApplyFilterEmptyQueryReturnsAll` assert `kinds == nil`. Leave the existing assertions on `result` unchanged.

- [ ] **Step 2: Add failing tier tests**

Add to `internal/ui/filter_test.go`:

```go
func TestApplyFilterAssignsTiersInPriorityOrder(t *testing.T) {
	all := []session.Session{
		{ID: "name", Dir: "/z", Name: "MMOA"},
		{ID: "text", Dir: "/a", LastMessage: "MMOA notes"},
		{ID: "path", Dir: "/mmoa-project"},
		{ID: "fuzzy", Dir: "/tmp/MM/other/apps"},
	}
	_, kinds := applyFilter(all, "mmoa")
	want := map[string]matchKind{
		"name": matchName, "text": matchText,
		"path": matchPath, "fuzzy": matchFuzzy,
	}
	for id, k := range want {
		if kinds[id] != k {
			t.Fatalf("%s: expected tier %v, got %v", id, k, kinds[id])
		}
	}
}

func TestApplyFilterRetainsFuzzyOnlyMatch(t *testing.T) {
	all := []session.Session{{ID: "fuzzy", Dir: "/tmp/MM/other/apps"}}
	result, kinds := applyFilter(all, "MMOA")
	if len(result) != 1 || result[0].ID != "fuzzy" || kinds["fuzzy"] != matchFuzzy {
		t.Fatalf("expected fuzzy-only match retained, got %+v / %+v", result, kinds)
	}
}
```

- [ ] **Step 3: Run the tests to verify they fail**

Run: `cd /home/plcbo/Projects/claudenator && go test ./internal/ui/ -run TestApplyFilter -v`
Expected: compile failure — `matchKind` and two-value `applyFilter` do not exist yet.

- [ ] **Step 4: Implement tiered `applyFilter`**

In `internal/ui/filter.go`: define `matchKind` and its constants plus `label()`; change `applyFilter` to return `([]session.Session, map[string]matchKind)`.

For each session, pick the first matching tier: `strings.Contains(strings.ToLower(s.Name), q)` → `matchName`; then `FirstMessage`/`LastMessage` → `matchText`; then `Dir`/`Branch` → `matchPath`; else fall back to `fuzzy.Find(query, []string{concatenatedFields})` returning any match → `matchFuzzy`; otherwise skip the session. `q` is `strings.ToLower(query)`. Empty query returns a copy of `all` and a nil map, as before.

- [ ] **Step 5: Run tests**

Run: `cd /home/plcbo/Projects/claudenator && go test ./internal/ui/ -run TestApplyFilter -v`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/ui/filter.go internal/ui/filter_test.go
git commit -m "feat: rank filter matches by field tier"
```

---

### Task 2: Show tiers in the UI

**Files:**
- Modify: `internal/ui/model.go`
- Modify: `internal/ui/model_test.go`
- Modify: `README.md`

**Interfaces:**
- Consumes: `applyFilter(all, query) ([]session.Session, map[string]matchKind)`, `matchKind.label()`, `sortSessions(sessions, col)`.
- Produces:
  - `func rowsFor(sessions []session.Session, kinds map[string]matchKind) []table.Row`
  - `Model.matchKinds map[string]matchKind`

- [ ] **Step 1: Adjust existing row-index tests**

In `internal/ui/model_test.go`, change the `rows[i][4]` assertions in `TestRowsForPrefersNameOverFirstMessageWhenSet` and `TestRowsForShowsFirstMessageSummaryTruncated` to `rows[i][5]` (the new `Match` column goes at index 1). Add a `nil` second argument to every `rowsFor(...)` call.

- [ ] **Step 2: Add failing badge and ordering tests**

Add to `internal/ui/model_test.go`:

```go
func TestRowsForShowsMatchBadge(t *testing.T) {
	sessions := []session.Session{{ID: "a", Dir: "/dir-a"}, {ID: "b", Dir: "/dir-b"}}
	kinds := map[string]matchKind{"a": matchName}
	rows := rowsFor(sessions, kinds)
	if rows[0][1] != "name" || rows[1][1] != "" {
		t.Fatalf("unexpected badges: %q / %q", rows[0][1], rows[1][1])
	}
}

func TestFilterTierOrderSurvivesSortColumn(t *testing.T) {
	now := time.Now()
	sessions := []session.Session{
		{ID: "fuzzy", Dir: "/aaa-fuzzy", LastMessage: "MM /other/apps", LastActive: now},
		{ID: "name", Dir: "/zzz-name", Name: "MMOA", LastActive: now.Add(-3 * time.Hour)},
		{ID: "text", Dir: "/mmm-text", LastMessage: "MMOA notes", LastActive: now.Add(-2 * time.Hour)},
	}
	m := New(sessions, nil, trash.Store{}, func(string) (int, bool) { return 0, false }, "/tmp")
	m = pressRune(m, '/')
	m = pressRunes(m, "MMOA")
	if m.visible[0].ID != "name" {
		t.Fatalf("expected name match first, got %s", m.visible[0].ID)
	}
	m = pressKey(m, tea.KeyEnter)
	m = pressRune(m, 's') // Dir ascending; tier must still win
	if m.visible[0].ID != "name" {
		t.Fatalf("expected name match to remain first after sort, got %s", m.visible[0].ID)
	}
}
```

Ensure `time` is imported in `model_test.go`.

- [ ] **Step 3: Run the tests to verify they fail**

Run: `cd /home/plcbo/Projects/claudenator && go test ./internal/ui/ -run 'TestRowsFor|TestFilterTierOrder' -v`
Expected: compile failure — `rowsFor` takes one argument; `matchKind` not referenced in model.

- [ ] **Step 4: Wire tiers into `Model` and rendering**

In `internal/ui/model.go`:
- Add `matchKinds map[string]matchKind` to `Model`.
- Add `{Title: "Match", Width: 7}` to `columns()` immediately after the existing width-2 running-indicator column.
- Change `rowsFor(sessions []session.Session, kinds map[string]matchKind) []table.Row` and set the new second cell to `kinds[s.ID].label()` (indexing a nil map is safe, and the zero `matchKind` already has an empty label from Task 1).
- In `New`, initialise `matchKinds` to nil and call `rowsFor(m.visible, m.matchKinds)`.
- In `refreshVisible`, capture both returns of `applyFilter`; call `sortSessions(visible, m.sortCol)` first, then `sort.SliceStable` by ascending `kinds[id]`; assign `m.visible = visible` and `m.matchKinds = kinds` before `m.table.SetRows(rowsFor(m.visible, m.matchKinds))`.
- In the `s` key handler, call `rowsFor(m.visible, m.matchKinds)`.

- [ ] **Step 5: Update README**

Change the `/` / `f` row in the usage table to: `Filter (fuzzy match on dir/branch/name/first prompt/last message; exact matches rank first and a Match column shows why)`.

- [ ] **Step 6: Run the full suite**

Run: `cd /home/plcbo/Projects/claudenator && go test ./... && go vet ./... && go build ./...`
Expected: all pass with no output from vet/build.

- [ ] **Step 7: Commit**

```bash
git add internal/ui/model.go internal/ui/model_test.go internal/ui/filter.go README.md
git commit -m "feat: show filter match tier in results"
```
