// Package board is the endgame tab: an editor for the board and Crate. Skully is
// only shown, as nothing can be put into it by hand.
package board

import (
	"slices"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

type area int

const (
	areaBoard area = iota
	areaCrate
	areaCount
)

type position struct{ row, col int }

type Model struct {
	state models.BoardState

	area        area
	boardCursor position
	crateCursor position

	picker *picker // non-nil while an item is being chosen
	last   models.ItemID
}

func NewModel() *Model {
	return &Model{}
}

// LoadFrom replaces the layout with the one from a loaded plan.
func (m *Model) LoadFrom(plan models.Plan) {
	*m = Model{state: plan.Board}
	m.state.Skully = slices.Clone(plan.Board.Skully)
}

// State returns a copy of the layout, the part of `models.Plan` this tab changes.
func (m *Model) State() models.BoardState {
	state := m.state
	state.Skully = slices.Clone(m.state.Skully)
	return state
}

// Capturing reports whether the tab needs all key presses, including the global ones.
func (m *Model) Capturing() bool {
	return m.picker != nil
}

func (m *Model) hasCrate() bool {
	for _, row := range m.state.Cells {
		if slices.Contains(row[:], data.ItemCrate) {
			return true
		}
	}
	return false
}

func (m *Model) crateHasItems() bool {
	return m.state.Crate != [models.CrateSize][models.CrateSize]models.ItemID{}
}

// allowedIn reports whether the item can be placed in the given area.
func allowedIn(a area, item models.Item) bool {
	if a == areaCrate {
		return item.Kind == models.ItemStation || item.Kind == models.ItemOther
	}
	return true
}

// run is a group of identical neighbouring items in the Skully stack.
type run struct {
	id    models.ItemID
	count int
}

// skullyRuns lists the stack from the top.
func (m *Model) skullyRuns() []run {
	var runs []run
	for i := len(m.state.Skully) - 1; i >= 0; i-- {
		id := m.state.Skully[i]
		if n := len(runs); n > 0 && runs[n-1].id == id {
			runs[n-1].count++
			continue
		}
		runs = append(runs, run{id: id, count: 1})
	}
	return runs
}
