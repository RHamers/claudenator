package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/RHamers/claudenator/internal/session"
)

func pressRunes(m Model, s string) Model {
	for _, r := range s {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	return m
}

func pressKey(m Model, t tea.KeyType) Model {
	updated, _ := m.Update(tea.KeyMsg{Type: t})
	return updated.(Model)
}

func TestApplyFilterNarrowsToMatches(t *testing.T) {
	all := []session.Session{
		{ID: "a", Dir: "/home/user/claudenator", Branch: "main"},
		{ID: "b", Dir: "/home/user/other-project", Branch: "main"},
	}
	result, _ := applyFilter(all, "claudenator")
	if len(result) != 1 || result[0].ID != "a" {
		t.Fatalf("expected only session a, got %+v", result)
	}
}

func TestApplyFilterEmptyQueryReturnsAll(t *testing.T) {
	all := []session.Session{{ID: "a"}, {ID: "b"}}
	result, kinds := applyFilter(all, "")
	if len(result) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(result))
	}
	if kinds != nil {
		t.Fatalf("expected nil kinds for empty query, got %+v", kinds)
	}
}

func TestApplyFilterMatchesName(t *testing.T) {
	all := []session.Session{
		{ID: "a", Dir: "/x", Name: "Fix the widget"},
		{ID: "b", Dir: "/y", Name: "Something else"},
	}
	result, _ := applyFilter(all, "widget")
	if len(result) != 1 || result[0].ID != "a" {
		t.Fatalf("expected only session a, got %+v", result)
	}
}

func TestApplyFilterMatchesFirstMessage(t *testing.T) {
	all := []session.Session{
		{ID: "a", Dir: "/x", FirstMessage: "help me refactor auth"},
		{ID: "b", Dir: "/y", FirstMessage: "unrelated"},
	}
	result, _ := applyFilter(all, "refactor")
	if len(result) != 1 || result[0].ID != "a" {
		t.Fatalf("expected only session a, got %+v", result)
	}
}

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

func TestSlashEntersFilterModeAndNarrowsLive(t *testing.T) {
	m := newTestModel() // sessions a(/z-dir) and b(/a-dir), from Task 5's helper
	m = pressRune(m, '/')
	m = pressRunes(m, "a-dir")
	if len(m.visible) != 1 || m.visible[0].Dir != "/a-dir" {
		t.Fatalf("expected only /a-dir visible, got %+v", m.visible)
	}
}

func TestFEntersFilterModeToo(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, 'f')
	m = pressRunes(m, "a-dir")
	if len(m.visible) != 1 || m.visible[0].Dir != "/a-dir" {
		t.Fatalf("expected only /a-dir visible, got %+v", m.visible)
	}
}

func TestEnterInFilterModeKeepsFilterAndReturnsToNormalMode(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, '/')
	m = pressRunes(m, "a-dir")
	m = pressKey(m, tea.KeyEnter)
	if m.mode != modeNormal {
		t.Fatalf("expected normal mode after Enter")
	}
	if len(m.visible) != 1 {
		t.Fatalf("expected filter to remain applied, got %d visible", len(m.visible))
	}
	// Normal-mode keys work again.
	m = pressRune(m, 'j')
}

func TestEscInFilterModeClearsFilterAndReturnsToNormalMode(t *testing.T) {
	m := newTestModel()
	m = pressRune(m, '/')
	m = pressRunes(m, "a-dir")
	m = pressKey(m, tea.KeyEsc)
	if m.mode != modeNormal {
		t.Fatalf("expected normal mode after Esc")
	}
	if len(m.visible) != 2 {
		t.Fatalf("expected filter cleared (both sessions visible), got %d", len(m.visible))
	}
}
