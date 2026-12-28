package board

import (
	tea "charm.land/bubbletea/v2"
	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

// Update handles a message and reports whether anything to be saved changed.
func (m *Model) Update(msg tea.Msg, ctx Context) (*Model, bool) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, false
	}
	// any other key cancels replacing the steps
	if key.String() != "g" {
		m.confirmReplace = false
	}
	if m.picker != nil {
		return m, m.handlePickerKey(key)
	}
	if m.showSteps {
		return m, m.handleStepKey(key, ctx)
	}

	switch key.String() {
	case "g":
		return m, m.generate(ctx)
	case "v":
		if m.route != nil {
			m.showSteps, m.step = true, firstOpenStep(m.route)
		}
	case "up":
		m.move(-1, 0)
	case "down":
		m.move(1, 0)
	case "left":
		m.move(0, -1)
	case "right":
		m.move(0, 1)
	case "tab":
		m.switchArea(1)
	case "shift+tab":
		m.switchArea(-1)
	case "enter":
		m.picker = &picker{area: m.area}
	case "space":
		return m, m.place(m.last)
	case "backspace", "delete":
		return m, m.remove()
	}
	return m, false
}

func (m *Model) handlePickerKey(key tea.KeyPressMsg) bool {
	p := m.picker
	switch key.String() {
	case "esc":
		m.picker = nil
	case "up":
		p.cursor = max(p.cursor-1, 0)
	case "down":
		p.cursor = max(min(p.cursor+1, len(p.matches())-1), 0)
	case "enter":
		items := p.matches()
		if len(items) == 0 {
			return false
		}
		m.picker = nil
		m.last = items[p.cursor].ID
		return m.place(m.last)
	case "backspace":
		if len(p.query) > 0 {
			p.query = p.query[:len(p.query)-1]
			p.cursor = 0
		}
	default:
		if key.Text != "" {
			p.query += key.Text
			p.cursor = 0
		}
	}
	return false
}

func (m *Model) move(rows, cols int) {
	clamp := func(v, size int) int { return max(0, min(v, size-1)) }
	switch m.area {
	case areaBoard:
		c := &m.boardCursor
		c.row, c.col = clamp(c.row+rows, models.BoardRows), clamp(c.col+cols, models.BoardCols)
	case areaCrate:
		c := &m.crateCursor
		c.row, c.col = clamp(c.row+rows, models.CrateSize), clamp(c.col+cols, models.CrateSize)
	}
}

// switchArea cycles between the board and the Crate, skipping the Crate if there is none.
func (m *Model) switchArea(delta int) {
	m.area = (m.area + area(delta) + areaCount) % areaCount
	if m.area == areaCrate && !hasCrate(m.state) {
		m.switchArea(delta)
	}
}

// cell is the board or Crate cell under the cursor.
func (m *Model) cell() *models.ItemID {
	if m.area == areaCrate {
		return &m.state.Crate[m.crateCursor.row][m.crateCursor.col]
	}
	return &m.state.Cells[m.boardCursor.row][m.boardCursor.col]
}

// place puts the item at the cursor. A unique item is moved there if it is
// already on the board or in the Crate.
func (m *Model) place(id models.ItemID) bool {
	item, ok := data.ItemsByID[id]
	if !ok || !allowedIn(m.area, item) {
		return false
	}
	if item.Unique {
		m.clearAll(id)
	}
	*m.cell() = id
	return true
}

// clearAll removes every occurrence of the item from the board and the Crate.
func (m *Model) clearAll(id models.ItemID) {
	clearRow := func(row []models.ItemID) {
		for i := range row {
			if row[i] == id {
				row[i] = ""
			}
		}
	}
	for r := range m.state.Cells {
		clearRow(m.state.Cells[r][:])
	}
	for r := range m.state.Crate {
		clearRow(m.state.Crate[r][:])
	}
}

// remove empties the cell at the cursor.
func (m *Model) remove() bool {
	cell := m.cell()
	if *cell == "" {
		return false
	}
	*cell = ""
	return true
}
