package board

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

const (
	cellWidth      = 7 // a label of up to 5 characters with a space on both sides
	checklistWidth = 20
	columnGap      = 2
	pickerRows     = 12
	pickerWidth    = 25
	skullyRows     = 6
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
	// the same border as the main window
	modalStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(shared.Colors.Border).Padding(0, 2)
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

// itemLabel is empty for a free cell, and "?" for an unknown item.
func itemLabel(id models.ItemID) string {
	if id == "" {
		return ""
	}
	if item, ok := data.ItemsByID[id]; ok {
		return item.Label
	}
	return "?"
}

func renderItem(id models.ItemID, selected bool) string {
	style := lipgloss.NewStyle().Width(cellWidth).PaddingLeft(1)
	if c := itemColor(id); c != nil {
		style = style.Foreground(c)
	}
	if selected {
		style = style.Reverse(true)
	}
	return style.Render(itemLabel(id))
}

// renderGrid draws a boxed grid; cell returns the content of one cell.
func renderGrid(rows, cols int, cell func(row, col int) string) string {
	line := func(left, middle, right string) string {
		segment := strings.Repeat("─", cellWidth)
		return dimStyle.Render(left + strings.Repeat(segment+middle, cols-1) + segment + right)
	}
	bar := dimStyle.Render("│")

	lines := []string{line("┌", "┬", "┐")}
	for r := range rows {
		if r > 0 {
			lines = append(lines, line("├", "┼", "┤"))
		}
		text := bar
		for c := range cols {
			text += cell(r, c) + bar
		}
		lines = append(lines, text)
	}
	return strings.Join(append(lines, line("└", "┴", "┘")), "\n")
}

func (m *Model) View(ctx Context) string {
	if m.showSteps {
		return m.stepView(ctx)
	}

	lair := renderGrid(models.BoardRows, models.BoardCols, func(r, c int) string {
		return renderItem(m.state.Cells[r][c], m.area == areaBoard && m.boardCursor == position{r, c})
	})
	crate := renderGrid(models.CrateSize, models.CrateSize, func(r, c int) string {
		return renderItem(m.state.Crate[r][c], m.area == areaCrate && m.crateCursor == position{r, c})
	})
	warning := ""
	if m.confirmReplace {
		warning = "Press g again to replace the existing steps. The done marks will be lost."
	}
	view := lipgloss.JoinVertical(lipgloss.Left,
		renderRunes(ctx.Runes)[0],
		lipgloss.NewStyle().Foreground(shared.Colors.RuneMoon).Render(warning),
		m.columns(renderChecklist(ctx), lair, renderContainers(m.state, crate)),
	)
	if m.picker == nil {
		return view
	}

	// the picker goes over the grid that is not being filled, so that the cell
	// being filled stays visible
	box := m.renderPicker()
	left, width := checklistWidth+columnGap, lipgloss.Width(lair)
	if m.picker.area == areaBoard {
		left, width = left+width+columnGap, lipgloss.Width(crate)
	}
	x := left + max(0, (width-lipgloss.Width(box))/2)
	// below the runes, the warning line and the column titles
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(view),
		lipgloss.NewLayer(box).X(x).Y(3).Z(1),
	).Render()
}

// columns puts the checklist, the Lair and whatever is on the right side by side.
func (m *Model) columns(checklist, lair, right string) string {
	column := lipgloss.NewStyle().MarginRight(columnGap)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		column.Width(checklistWidth).Render(checklist),
		column.Render(titleStyle.Render("Lair")+"\n"+lair),
		right,
	)
}

type runeType struct {
	id    models.RuneType
	color color.Color
}

var runeTypes = []runeType{
	{models.RuneIce, shared.Colors.RuneIce},
	{models.RunePoison, shared.Colors.RunePoison},
	{models.RuneBlood, shared.Colors.RuneBlood},
	{models.RuneMoon, shared.Colors.RuneMoon},
	{models.RuneDeath, shared.Colors.RuneDeath},
	{models.RuneCosmic, shared.Colors.RuneCosmic},
}

// renderRunes shows each set of counts on its own line, in aligned columns.
func renderRunes(sets ...map[models.RuneType]int) []string {
	rows := make([]string, len(sets))
	for i, r := range runeTypes {
		width := 0
		for _, set := range sets {
			width = max(width, len(strconv.Itoa(set[r.id])))
		}
		style := lipgloss.NewStyle().Foreground(r.color)
		for row, set := range sets {
			if i > 0 {
				rows[row] += "   "
			}
			rows[row] += style.Render(fmt.Sprintf("%s %*d", r.id, width, set[r.id]))
		}
	}
	return rows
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

// renderContainers draws the Crate, with its grid already rendered, and Skully.
func renderContainers(state models.BoardState, grid string) string {
	lines := []string{titleStyle.Render("Crate")}
	switch {
	case hasCrate(state):
		lines = append(lines, grid)
	case crateHasItems(state):
		lines = append(lines, lipgloss.NewStyle().Foreground(shared.Colors.Bad).Render("Has items, but there is\nno Crate on the board"))
	default:
		lines = append(lines, dimStyle.Render("No Crate on the board"))
	}

	lines = append(lines, "", titleStyle.Render("Skully"))
	runs := skullyRuns(state.Skully)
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
	// a fixed size, so that the box does not jump around while typing
	content := lipgloss.NewStyle().Width(pickerWidth).Height(pickerRows + 2)
	return modalStyle.Render(content.Render(strings.Join(lines, "\n")))
}

func (m *Model) GetHelpItems() []string {
	if m.showSteps {
		return m.stepHelpItems()
	}
	if m.picker != nil {
		return []string{
			shared.Styles.Help.Render("type to filter"),
			shared.Styles.Help.Render("↑ / ↓  choose"),
			shared.Styles.Help.Render("enter  place"),
			shared.Styles.Help.Render("esc  cancel"),
		}
	}
	items := []string{
		shared.Styles.Help.Render("arrows  move"),
		shared.Styles.Help.Render("tab  board/crate"),
		shared.Styles.Help.Render("enter  choose item"),
		shared.Styles.Help.Render("space  repeat"),
		shared.Styles.Help.Render("backspace  remove"),
		shared.Styles.Help.Render("g  make steps"),
	}
	if m.route != nil {
		items = append(items, shared.Styles.Help.Render("v  view steps"))
	}
	return items
}
