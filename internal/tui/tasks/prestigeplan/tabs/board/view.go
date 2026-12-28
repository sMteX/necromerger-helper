package board

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

const (
	cellWidth  = 7 // a label of up to 5 characters with a space on both sides
	pickerRows = 12
	skullyRows = 6
)

// Context is the data from the other tabs shown next to the board.
type Context struct {
	Runes        map[models.RuneType]int
	Have, Target map[models.LegendaryID]int
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(shared.Colors.Dim)
	cursorStyle = lipgloss.NewStyle().Reverse(true)
	orange      = lipgloss.Color("#FB923C")
	gray        = lipgloss.Color("#9CA3AF") // lighter than the grid lines
)

// itemColor grays out what gets removed and leaves what has to stay uncolored.
// Stations and Legendaries follow the Legendary they lead to.
func itemColor(id models.ItemID) color.Color {
	kind := data.ItemsByID[id].Kind
	if kind == models.ItemCreature || kind == models.ItemOther || id == data.ItemCrate {
		return gray
	}
	switch base, _, _ := strings.Cut(string(id), "_"); {
	case base == "grave" || base == "lectern" || base == "lich" || base == "reaper" || id == "the_cursed":
		return shared.Colors.Mana
	case base == "supply" || base == "fridge" || base == "gorgon" || base == "cyclops" || id == "the_colossus":
		return shared.Colors.Slime
	case base == "altar" || base == "portal" || base == "harpy" || base == "archdemon" || id == "the_infernal":
		return shared.Colors.Bad
	case base == "foul" || base == "robo" || base == "singularity" || base == "binary" || base == "tercet":
		return orange
	case base == "crashed" || base == "shield":
		return shared.Colors.RuneCosmic
	case base == "soul" || base == "meteor" || base == "prism":
		return shared.Colors.RuneDeath
	}
	return nil
}

func renderItem(id models.ItemID, selected bool) string {
	label := ""
	if id != "" {
		label = "?"
		if item, ok := data.ItemsByID[id]; ok {
			label = item.Label
		}
	}
	style := lipgloss.NewStyle().Width(cellWidth).PaddingLeft(1)
	if c := itemColor(id); c != nil {
		style = style.Foreground(c)
	}
	if selected {
		style = style.Reverse(true)
	}
	return style.Render(label)
}

// renderGrid draws a boxed grid; cursor is nil when the grid is not focused.
func renderGrid(rows [][]models.ItemID, cursor *position) string {
	cols := len(rows[0])
	line := func(left, middle, right string) string {
		segment := strings.Repeat("─", cellWidth)
		return dimStyle.Render(left + strings.Repeat(segment+middle, cols-1) + segment + right)
	}
	bar := dimStyle.Render("│")

	lines := []string{line("┌", "┬", "┐")}
	for r, row := range rows {
		if r > 0 {
			lines = append(lines, line("├", "┼", "┤"))
		}
		text := bar
		for c, id := range row {
			text += renderItem(id, cursor != nil && *cursor == position{r, c}) + bar
		}
		lines = append(lines, text)
	}
	return strings.Join(append(lines, line("└", "┴", "┘")), "\n")
}

func (m *Model) View(ctx Context) string {
	cells := make([][]models.ItemID, models.BoardRows)
	for r := range cells {
		cells[r] = m.state.Cells[r][:]
	}
	var cursor *position
	if m.area == areaBoard {
		cursor = &m.boardCursor
	}

	right := m.renderContainers()
	if m.picker != nil {
		right = m.renderPicker()
	}
	column := lipgloss.NewStyle().MarginRight(2)
	return lipgloss.JoinVertical(lipgloss.Left,
		renderRunes(ctx.Runes),
		"",
		lipgloss.JoinHorizontal(lipgloss.Top,
			column.Width(20).Render(renderChecklist(ctx)),
			column.Render(titleStyle.Render("Lair")+"\n"+renderGrid(cells, cursor)),
			right,
		),
	)
}

func renderRunes(runes map[models.RuneType]int) string {
	var parts []string
	for _, r := range []struct {
		id    models.RuneType
		color color.Color
	}{
		{models.RuneIce, shared.Colors.RuneIce},
		{models.RunePoison, shared.Colors.RunePoison},
		{models.RuneBlood, shared.Colors.RuneBlood},
		{models.RuneMoon, shared.Colors.RuneMoon},
		{models.RuneDeath, shared.Colors.RuneDeath},
		{models.RuneCosmic, shared.Colors.RuneCosmic},
	} {
		parts = append(parts, lipgloss.NewStyle().Foreground(r.color).Render(fmt.Sprintf("%s %d", r.id, runes[r.id])))
	}
	return strings.Join(parts, "   ")
}

// renderChecklist shows owned/planned for every Legendary that is owned or planned.
func renderChecklist(ctx Context) string {
	// the empty line puts the first entry level with the first row of the grids
	lines := []string{titleStyle.Render("Legendaries"), ""}
	for _, l := range data.Legendaries {
		have, target := ctx.Have[l.ID], ctx.Target[l.ID]
		if have == 0 && target == 0 {
			continue
		}
		progress := fmt.Sprintf("%d/%d", have, target)
		if have >= target {
			progress = lipgloss.NewStyle().Foreground(shared.Colors.Good).Render(progress)
		}
		lines = append(lines, lipgloss.NewStyle().Width(14).Render(l.Name)+progress)
	}
	if len(lines) == 2 {
		lines = append(lines, dimStyle.Render("none planned"))
	}
	return strings.Join(lines, "\n")
}

// renderContainers draws the Crate and Skully.
func (m *Model) renderContainers() string {
	crate := make([][]models.ItemID, models.CrateSize)
	for r := range crate {
		crate[r] = m.state.Crate[r][:]
	}
	var cursor *position
	if m.area == areaCrate {
		cursor = &m.crateCursor
	}

	lines := []string{titleStyle.Render("Crate")}
	switch {
	case m.hasCrate():
		lines = append(lines, renderGrid(crate, cursor))
	case m.crateHasItems():
		lines = append(lines, lipgloss.NewStyle().Foreground(shared.Colors.Bad).Render("Has items, but there is\nno Crate on the board"))
	default:
		lines = append(lines, dimStyle.Render("No Crate on the board"))
	}

	lines = append(lines, "", titleStyle.Render("Skully"))
	runs := m.skullyRuns()
	if len(runs) == 0 {
		lines = append(lines, dimStyle.Render("empty"))
	}
	for i, r := range runs {
		if i == skullyRows {
			lines = append(lines, dimStyle.Render("…"))
			break
		}
		lines = append(lines, fmt.Sprintf("%s x%d", renderItem(r.id, false), r.count))
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderPicker() string {
	p := m.picker
	lines := []string{titleStyle.Render("Choose item"), "> " + p.query + cursorStyle.Render(" ")}
	items := p.matches()
	if len(items) == 0 {
		lines = append(lines, dimStyle.Render("nothing matches"))
	}
	first := max(0, p.cursor-pickerRows+1)
	for i := first; i < len(items) && i < first+pickerRows; i++ {
		name := items[i].Name
		if i == p.cursor {
			name = cursorStyle.Render(name)
		}
		lines = append(lines, renderItem(items[i].ID, false)+" "+name)
	}
	return lipgloss.NewStyle().Width(25).Render(strings.Join(lines, "\n"))
}

func (m *Model) GetHelpItems() []string {
	if m.picker != nil {
		return []string{
			shared.Styles.Help.Render("type to filter"),
			shared.Styles.Help.Render("↑ / ↓  choose"),
			shared.Styles.Help.Render("enter  place"),
			shared.Styles.Help.Render("esc  cancel"),
		}
	}
	return []string{
		shared.Styles.Help.Render("arrows  move"),
		shared.Styles.Help.Render("tab  board/crate"),
		shared.Styles.Help.Render("enter  choose item"),
		shared.Styles.Help.Render("space  repeat"),
		shared.Styles.Help.Render("backspace  remove"),
	}
}
