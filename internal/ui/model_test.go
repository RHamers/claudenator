package ui

import (
	"testing"
	"time"

	"github.com/RHamers/claudenator/internal/session"
	"github.com/RHamers/claudenator/internal/trash"
	tea "github.com/charmbracelet/bubbletea"
)

func testSessions() []session.Session {
	now := time.Now()
	return []session.Session{
		{ID: "a", Provider: "claude-code", Dir: "/z-dir", Branch: "main", LastActive: now},
		{ID: "b", Provider: "claude-code", Dir: "/a-dir", Branch: "zzz", LastActive: now.Add(-time.Hour)},
	}
}

func newTestModel() Model {
	providers := map[string]session.Provider{}
	findRunning := func(string) (int, bool) { return 0, false }
	return New(testSessions(), providers, trash.Store{}, findRunning, "/tmp")
}

func pressRune(m Model, r rune) Model {
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	return updated.(Model)
}

func TestNewSortsByLastActiveDescendingByDefault(t *testing.T) {
	m := newTestModel()
	if m.visible[0].ID != "a" {
		t.Fatalf("expected most recent session (a) first, got %q", m.visible[0].ID)
	}
}

func TestNavigationDownMovesCursor(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, 'j')
	if m.table.Cursor() != 1 {
		t.Fatalf("expected cursor 1, got %d", m.table.Cursor())
	}
}

func TestNavigationUpMovesCursorBack(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, 'j')
	m = pressRune(m, 'k')
	if m.table.Cursor() != 0 {
		t.Fatalf("expected cursor 0, got %d", m.table.Cursor())
	}
}

func TestGGJumpsToTop(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, 'j') // move to 1
	m = pressRune(m, 'g')
	m = pressRune(m, 'g')
	if m.table.Cursor() != 0 {
		t.Fatalf("expected cursor 0 after gg, got %d", m.table.Cursor())
	}
}

func TestCapitalGJumpsToBottom(t *testing.T) {
	m := newTestModel()
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	m = updated.(Model)
	if m.table.Cursor() != 1 {
		t.Fatalf("expected cursor 1 after G, got %d", m.table.Cursor())
	}
}

func TestSortCyclesToDirThenBranchThenBack(t *testing.T) {
	m := newTestModel()

	m = pressRune(m, 's') // Dir ascending
	if m.visible[0].Dir != "/a-dir" {
		t.Fatalf("after first sort, expected /a-dir first, got %q", m.visible[0].Dir)
	}

	m = pressRune(m, 's') // Branch ascending
	if m.visible[0].Branch != "main" {
		t.Fatalf("after second sort, expected main first, got %q", m.visible[0].Branch)
	}

	m = pressRune(m, 's') // back to LastActive descending
	if m.visible[0].ID != "a" {
		t.Fatalf("after third sort, expected a first again, got %q", m.visible[0].ID)
	}
}

func TestRowsForShowsRunningIndicatorOnlyForRunningSessions(t *testing.T) {
	sessions := []session.Session{
		{ID: "a", Dir: "/dir-a", Running: true},
		{ID: "b", Dir: "/dir-b", Running: false},
	}
	rows := rowsFor(sessions, nil)
	if rows[0][0] == "" {
		t.Fatalf("expected running session to have a non-empty indicator, got row %+v", rows[0])
	}
	if rows[1][0] != "" {
		t.Fatalf("expected non-running session to have an empty indicator, got %q", rows[1][0])
	}
}

func TestRowsForPrefersNameOverFirstMessageWhenSet(t *testing.T) {
	sessions := []session.Session{
		{ID: "a", Dir: "/dir-a", FirstMessage: "please refactor this function", Name: "auth-refactor"},
		{ID: "b", Dir: "/dir-b", FirstMessage: "short prompt"},
	}
	rows := rowsFor(sessions, nil)
	if rows[0][5] != "auth-refactor" {
		t.Fatalf("expected named session to show its name, got %q", rows[0][5])
	}
	if rows[1][5] != "short prompt" {
		t.Fatalf("expected unnamed session to fall back to first message, got %q", rows[1][5])
	}
}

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

func TestQKeyQuitsWithoutSettingPendingResume(t *testing.T) {
	m := newTestModel()
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = updated.(Model)

	if cmd == nil {
		t.Fatalf("expected a non-nil tea.Cmd (tea.Quit) when pressing q")
	}
	if m.PendingResume() != nil {
		t.Fatalf("expected quitting not to set a pending resume")
	}
}

func TestRowsForShowsFirstMessageSummaryTruncated(t *testing.T) {
	sessions := []session.Session{
		{ID: "a", Dir: "/dir-a", FirstMessage: "please refactor this very long function so it reads cleanly end to end"},
		{ID: "b", Dir: "/dir-b", FirstMessage: "short prompt"},
	}
	rows := rowsFor(sessions, nil)
	if got := rows[0][5]; len([]rune(got)) != 40 || got[len(got)-3:] != "…" {
		t.Fatalf("expected long first message truncated to 40 runes with ellipsis, got %q (len %d)", got, len([]rune(got)))
	}
	if rows[1][5] != "short prompt" {
		t.Fatalf("expected short first message unchanged, got %q", rows[1][5])
	}
}

func TestNavigationOnEmptyListDoesNotPanic(t *testing.T) {
	providers := map[string]session.Provider{}
	findRunning := func(string) (int, bool) { return 0, false }
	m := New(nil, providers, trash.Store{}, findRunning, "/tmp")
	m = pressRune(m, 'j')
	m = pressRune(m, 'k')
	_ = m.selected() // must not panic
}
