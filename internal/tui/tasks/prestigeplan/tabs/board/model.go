// Package board is the endgame tab: an editor for the board and Crate, and a
// viewer for the steps to fill the board. Skully is only shown, as nothing can be
// put into it by hand.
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

	route          *models.Route // nil until made
	showSteps      bool          // whether the steps are shown instead of the editor
	step           int           // 0 is the starting position
	confirmReplace bool          // "g" was pressed on a route with progress
}

func NewModel() *Model {
	return &Model{}
}

// LoadFrom replaces the layout and route with those of a loaded plan.
func (m *Model) LoadFrom(plan models.Plan) {
	*m = Model{state: plan.Board, route: cloneRoute(plan.Route)}
	m.state.Skully = slices.Clone(plan.Board.Skully)
	if m.route != nil && len(m.route.Steps) > 0 {
		m.showSteps, m.step = true, firstOpenStep(m.route)
	} else {
		m.route = nil
	}
}

// State returns a copy of the layout, the part of `models.Plan` the editor changes.
func (m *Model) State() models.BoardState {
	state := m.state
	state.Skully = slices.Clone(m.state.Skully)
	return state
}

// Capturing reports whether the tab needs all key presses, including the global ones.
func (m *Model) Capturing() bool {
	return m.picker != nil
}

func hasCrate(state models.BoardState) bool {
	for _, row := range state.Cells {
		if slices.Contains(row[:], data.ItemCrate) {
			return true
		}
	}
	return false
}

func crateHasItems(state models.BoardState) bool {
	return state.Crate != [models.CrateSize][models.CrateSize]models.ItemID{}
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
func skullyRuns(stack []models.ItemID) []run {
	var runs []run
	for i := len(stack) - 1; i >= 0; i-- {
		id := stack[i]
		if n := len(runs); n > 0 && runs[n-1].id == id {
			runs[n-1].count++
			continue
		}
		runs = append(runs, run{id: id, count: 1})
	}
	return runs
}
