package prestigeplan

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(m *Model, keys ...tea.KeyPressMsg) {
	for _, k := range keys {
		m.Update(k)
	}
}

func typed(s string) []tea.KeyPressMsg {
	var keys []tea.KeyPressMsg
	for _, r := range s {
		keys = append(keys, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return keys
}

var (
	f5        = tea.KeyPressMsg{Code: tea.KeyF5}
	enter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	tab       = tea.KeyPressMsg{Code: tea.KeyTab}
	right     = tea.KeyPressMsg{Code: tea.KeyRight}
	space     = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	backspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
)

func TestBoardEditing(t *testing.T) {
	m := New()
	m.plansDir = t.TempDir()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m, f5)

	press(m, enter)
	press(m, typed("crate")...)
	press(m, enter, right, enter)
	press(m, typed("gr5")...)
	press(m, enter, right, space)

	cells := m.boardTab.State().Cells[0]
	if cells[0] != "crate" || cells[1] != "grave_5" || cells[2] != "grave_5" {
		t.Errorf("Unexpected first row: %v", cells)
	}

	// into the Crate, where Legendaries cannot go
	press(m, tab, enter)
	press(m, typed("lich")...)
	press(m, enter)
	if got := m.boardTab.State().Crate[0][0]; got != "" {
		t.Errorf("Expected an empty Crate cell, got %q", got)
	}
	press(m, tea.KeyPressMsg{Code: tea.KeyEscape})

	// Tab goes straight back to the board, as Skully cannot be edited
	press(m, tab, backspace)
	if got := m.boardTab.State().Cells[0][2]; got != "" {
		t.Errorf("Expected the board cell to be emptied, got %q", got)
	}
	if !m.planDirty {
		t.Error("Expected unsaved changes")
	}
}

func TestUniqueItemsMove(t *testing.T) {
	m := New()
	m.plansDir = t.TempDir()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m, f5, enter)
	press(m, typed("cage")...)
	press(m, enter, right, space)

	cells := m.boardTab.State().Cells[0]
	if cells[0] != "" || cells[1] != "cage" {
		t.Errorf("Expected the Cage to move, got %v", cells)
	}

	// from the board into the Crate
	press(m, right, enter)
	press(m, typed("crate")...)
	press(m, enter, tab, enter)
	press(m, typed("cage")...)
	press(m, enter)

	state := m.boardTab.State()
	if state.Cells[0][1] != "" || state.Crate[0][0] != "cage" {
		t.Errorf("Expected the Cage only in the Crate, got %v and %v", state.Cells[0], state.Crate[0])
	}
}

func TestStepsAreSavedWithProgress(t *testing.T) {
	m := New()
	m.plansDir = t.TempDir()
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	m.legendariesTab.LegendaryCounts["lich"] = 3
	press(m, f5)
	press(m, typed("g")...)

	route := m.boardTab.Route()
	if route == nil || len(route.Steps) != 4 {
		t.Fatalf("Expected the start and three steps, got %+v", route)
	}
	if !m.planDirty {
		t.Error("Expected unsaved changes")
	}

	// mark the first step done and move on to the second
	press(m, right, enter)
	if !m.boardTab.Route().Steps[1].Done || m.boardTab.Route().Steps[2].Done {
		t.Error("Expected only the first step to be done")
	}

	// redoing the steps takes a second press while there is progress
	press(m, typed("g")...)
	if !m.boardTab.Route().Steps[1].Done {
		t.Error("Expected the steps to stay after one press")
	}

	path := filepath.Join(m.plansDir, "plan.json")
	m.savePlan("test", "", path)
	m.newPlan()
	m.loadPlan(path)
	loaded := m.boardTab.Route()
	if loaded == nil || len(loaded.Steps) != 4 || !loaded.Steps[1].Done {
		t.Fatalf("Expected the steps and progress to be loaded, got %+v", loaded)
	}
	m.View()

	// back in the editor and into the steps again
	press(m, typed("v")...)
	press(m, typed("v")...)
	press(m, typed("g")...)
	press(m, typed("g")...)
	if m.boardTab.Route().Steps[1].Done {
		t.Error("Expected new steps after confirming")
	}
}

func TestPickerGetsGlobalKeys(t *testing.T) {
	m := New()
	m.plansDir = t.TempDir()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	press(m, f5, enter)

	for _, key := range typed("qx") {
		if _, cmd := m.Update(key); cmd != nil {
			t.Errorf("Expected %q to be typed, got a command", key.Text)
		}
	}
	if m.menu != nil {
		t.Error("Expected the plan menu to stay closed")
	}

	press(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.boardTab.Capturing() {
		t.Error("Expected escape to close the picker")
	}
}
